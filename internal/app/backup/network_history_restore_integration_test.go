package backup

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/antimage/antimage/internal/app/migrations"
	ni "github.com/antimage/antimage/internal/app/networkintelligence"
	"github.com/go-sql-driver/mysql"
)

// Opt-in native dump/restore against disposable loopback database services.
// Only this test's uniquely named source/target schemas are created or dropped.
func TestNetworkHistoryNativeBackupRestoreExternalDatabase(t *testing.T) {
	raw := os.Getenv("ANTIMAGE_TEST_NETWORK_HISTORY_BACKUP")
	if raw == "" {
		t.Skip("requires disposable local MySQL/MariaDB backup service")
	}
	u, err := url.Parse(raw)
	if err != nil || u.User == nil || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") {
		t.Fatal("disposable loopback database URL required")
	}
	dialect := os.Getenv("ANTIMAGE_NI_BACKUP_DIALECT")
	if dialect != "mysql" && dialect != "mariadb" {
		t.Fatal("explicit mysql/mariadb test dialect required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	password, _ := u.User.Password()
	cfg := mysql.NewConfig()
	cfg.User, cfg.Passwd, cfg.Net, cfg.Addr, cfg.ParseTime = u.User.Username(), password, "tcp", u.Host, true
	server, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	stamp := time.Now().UnixNano()
	open := func(role string) (*sql.DB, string) {
		t.Helper()
		name := fmt.Sprintf("antimage_ni_backup_%s_%d", role, stamp)
		if _, err := server.ExecContext(ctx, "CREATE DATABASE "+name+" CHARACTER SET utf8mb4"); err != nil {
			t.Fatal(err)
		}
		options := *cfg
		options.DBName = name
		db, err := sql.Open("mysql", options.FormatDSN())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = db.Close()
			cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if _, err := server.ExecContext(cleanup, "DROP DATABASE "+name); err != nil {
				t.Error(err)
			}
		})
		if err := migrations.RunMigrations(ctx, db, dialect); err != nil {
			t.Fatal(err)
		}
		copy := *u
		copy.Path = "/" + name
		return db, copy.String()
	}
	source, sourceURL := open("source")
	target, targetURL := open("target")
	exec := func(db *sql.DB, query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(source, `INSERT INTO users (id,username,used_traffic) VALUES (42,'source-user',123456),(43,'other-user',5678)`)
	now := time.Now().UTC().Truncate(time.Millisecond)
	sourceRTT := 42.5
	for _, user := range []int64{42, 43} {
		if err := (&ni.HistoryRepository{DB: source}).Add(ctx, ni.DurableQualityPoint{NodeID: 7, UserID: user, ObservedAt: now, ACKRTTMilliseconds: &sourceRTT}, now); err != nil {
			t.Fatal(err)
		}
		if err := (&ni.HistoryRepository{DB: source, IncludeUDP: true}).AddUDP(ctx, ni.DurableUDPQualityPoint{NodeID: 7, UserID: user, Leg: "upload", ObservedAt: now, TransactionRTTMilliseconds: &sourceRTT, Samples: 2}, now); err != nil {
			t.Fatal(err)
		}
	}
	sourceDir, targetDir := t.TempDir(), t.TempDir()
	for _, dir := range []string{sourceDir, targetDir} {
		if err := os.WriteFile(filepath.Join(dir, "flags"), []byte("disabled"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	sourceEnv := filepath.Join(t.TempDir(), "panel.env")
	if err := os.WriteFile(sourceEnv, []byte("ANTIMAGE_NETWORK_INTELLIGENCE_ENABLED=false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	targetEnv := filepath.Join(t.TempDir(), "panel.env")
	exporter := NewService(source, dialect, sourceURL, WithFileRoots([]FileRoot{{ArchiveName: "etc_antimage", Path: sourceDir}, {ArchiveName: "antimage_env", Path: sourceEnv}}))
	archive, err := exporter.Export(ctx, ScopeFull)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(archive.Path)
	importer := NewService(target, dialect, targetURL, WithFileRoots([]FileRoot{{ArchiveName: "etc_antimage", Path: targetDir}, {ArchiveName: "antimage_env", Path: targetEnv}}), WithRestoreJournalDir(filepath.Join(t.TempDir(), "journal")))
	if _, err := importer.Import(ctx, archive.Path); err != nil {
		t.Fatal(err)
	}
	assertState := func(wantRTT float64, wantUsage int64, wantCount int) {
		t.Helper()
		points, err := (&ni.HistoryRepository{DB: target}).List(ctx, 7, 42, now.Add(-time.Hour))
		if err != nil || len(points) != 1 || points[0].ACKRTTMilliseconds == nil || *points[0].ACKRTTMilliseconds != wantRTT {
			t.Fatalf("history changed: %+v %v", points, err)
		}
		var usage int64
		if err := target.QueryRowContext(ctx, "SELECT used_traffic FROM users WHERE id=42").Scan(&usage); err != nil || usage != wantUsage {
			t.Fatalf("accounting changed: %d %v", usage, err)
		}
		var count int
		if err := target.QueryRowContext(ctx, "SELECT COUNT(*) FROM network_quality_history").Scan(&count); err != nil || count != wantCount {
			t.Fatalf("history count=%d err=%v", count, err)
		}
		udp, err := (&ni.HistoryRepository{DB: target, IncludeUDP: true}).ListUDP(ctx, 7, 42, now.Add(-time.Hour))
		if err != nil || len(udp) != 1 || udp[0].TransactionRTTMilliseconds == nil || *udp[0].TransactionRTTMilliseconds != wantRTT || udp[0].Leg != "upload" || udp[0].Samples != 2 || !udp[0].ObservedAt.Equal(now) {
			t.Fatalf("UDP history changed: %+v %v", udp, err)
		}
		if err := target.QueryRowContext(ctx, "SELECT COUNT(*) FROM network_udp_quality_history").Scan(&count); err != nil || count != wantCount {
			t.Fatalf("UDP history count=%d err=%v", count, err)
		}
	}
	assertState(sourceRTT, 123456, 2)
	other, err := (&ni.HistoryRepository{DB: target}).List(ctx, 7, 43, now.Add(-time.Hour))
	if err != nil || len(other) != 1 || other[0].UserID != 43 {
		t.Fatal("cross-user restore scope", err)
	}
	// An actual file-restore failure after SQL import must roll the entire
	// destination history/accounting snapshot back, not merely reject the file.
	exec(target, "DELETE FROM network_quality_history")
	exec(target, "DELETE FROM network_udp_quality_history")
	exec(target, "UPDATE users SET used_traffic=2222 WHERE id=42")
	changed := 77.0
	if err := (&ni.HistoryRepository{DB: target, IncludeUDP: true}).AddUDP(ctx, ni.DurableUDPQualityPoint{NodeID: 7, UserID: 42, Leg: "upload", ObservedAt: now, TransactionRTTMilliseconds: &changed, Samples: 2}, now); err != nil {
		t.Fatal(err)
	}
	if err := (&ni.HistoryRepository{DB: target}).Add(ctx, ni.DurableQualityPoint{NodeID: 7, UserID: 42, ObservedAt: now, ACKRTTMilliseconds: &changed}, now); err != nil {
		t.Fatal(err)
	}
	beforeEnv := []byte("SQLALCHEMY_DATABASE_URL=" + targetURL + "\nANTIMAGE_NETWORK_INTELLIGENCE_ENABLED=true\n")
	if err := os.WriteFile(targetEnv, beforeEnv, 0600); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("destination-before-failure"), 0600); err != nil {
		t.Fatal(err)
	}
	journal := filepath.Join(t.TempDir(), "journal")
	// The env remains readable for preflight; restoring the directory payload
	// onto an existing regular file fails only after SQL and the env restore.
	failed := NewService(target, dialect, targetURL, WithFileRoots([]FileRoot{{ArchiveName: "antimage_env", Path: targetEnv}, {ArchiveName: "etc_antimage", Path: blocker}}), WithRestoreJournalDir(journal))
	if _, err := failed.Import(ctx, archive.Path); err == nil || !strings.Contains(err.Error(), "rolled back") {
		t.Fatalf("did not exercise automatic restore rollback: %v", err)
	}
	assertState(changed, 2222, 1)
	content, err := os.ReadFile(blocker)
	if err != nil || string(content) != "destination-before-failure" {
		t.Fatalf("config not rolled back: %q %v", content, err)
	}
	content, err = os.ReadFile(targetEnv)
	if err != nil || string(content) != string(beforeEnv) {
		t.Fatalf("environment did not roll back: %v", err)
	}
	if _, err := os.Stat(journal); !os.IsNotExist(err) {
		t.Fatalf("restore journal retained: %v", err)
	}
	t.Logf("PASS: %s native full backup/restore and failed file-restore rollback preserve scoped quality history, accounting and config", dialect)
}
