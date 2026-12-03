package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/antimage/antimage/internal/app/migrations"
	ni "github.com/antimage/antimage/internal/app/networkintelligence"
	"github.com/antimage/antimage/internal/app/nodecontroller"
)

type udpHistorySource struct {
	points []ni.UDPHistoryPoint
	calls  int
}

func (*udpHistorySource) List(context.Context, nodecontroller.Request) (nodecontroller.NodeListResult, error) {
	return nodecontroller.NodeListResult{Nodes: []nodecontroller.NodeListItem{{ID: 7, Status: "connected"}}}, nil
}
func (s *udpHistorySource) NetworkIntelligence(context.Context, int64) (json.RawMessage, error) {
	s.calls++
	return json.Marshal(map[string]any{"history": map[string]any{"udp_points": s.points}})
}

func TestNetworkHistoryUDPWorkerRotatesAccountsAndDeduplicates(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	if err := migrations.RunMigrations(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	value := 20.0
	source := &udpHistorySource{}
	for user := int64(1); user <= 11; user++ {
		for _, leg := range []string{"upload", "download"} {
			at := now
			if user == 11 {
				at = at.Add(-2 * time.Minute)
			}
			source.points = append(source.points, ni.UDPHistorySample(ni.DurableUDPQualityPoint{NodeID: 7, UserID: user, Leg: leg, ObservedAt: at, TransactionRTTMilliseconds: &value, Samples: 1}))
		}
	}
	for _, at := range []time.Time{now.Add(time.Second), now.Add(-31 * time.Minute)} {
		source.points = append(source.points, ni.UDPHistorySample(ni.DurableUDPQualityPoint{NodeID: 7, UserID: 42, Leg: "upload", ObservedAt: at, TransactionRTTMilliseconds: &value, Samples: 1}))
	}
	bad := source.points[0]
	bad.NodeID = 8
	bad.UserID = 43
	source.points = append(source.points, bad)
	bad = source.points[0]
	bad.UserID = 44
	loss := 0.0
	bad.PacketLoss = &loss
	source.points = append(source.points, bad)
	repo := &ni.HistoryRepository{DB: db, IncludeUDP: true}
	run := func(count int) {
		ticks := make(chan time.Time, count)
		for range count {
			ticks <- now
		}
		close(ticks)
		nodecontroller.RunNetworkHistoryCollector(ctx, ticks, source, repo, func() time.Time { return now })
	}
	run(1)
	var users, rows int
	if err := db.QueryRow("SELECT COUNT(DISTINCT user_id),COUNT(*) FROM network_udp_quality_history").Scan(&users, &rows); err != nil || users != 8 || rows != 16 {
		t.Fatalf("eight-account admission: users=%d rows=%d err=%v", users, rows, err)
	}
	run(2)
	if err := db.QueryRow("SELECT COUNT(DISTINCT user_id),COUNT(*) FROM network_udp_quality_history").Scan(&users, &rows); err != nil || users != 11 || rows != 22 {
		t.Fatalf("rotation/restart/duplicates: users=%d rows=%d err=%v", users, rows, err)
	}
	var tcp int
	if err := db.QueryRow("SELECT COUNT(*) FROM network_quality_history").Scan(&tcp); err != nil || tcp != 0 {
		t.Fatal("UDP acquired ACK history", tcp, err)
	}
	if source.calls != 3 {
		t.Fatalf("unexpected per-account RPCs: %d", source.calls)
	}
}

func TestNetworkHistoryUDPAuthorizedAPIHasDistinctMethod(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTIMAGE_DATA_DIR", dir)
	s, err := New(Config{Database: "sqlite:///" + filepath.ToSlash(filepath.Join(dir, "panel.sqlite")), CertificateBase: filepath.Join(dir, "certs"), NetworkIntelligenceEnabled: true, NetworkHistoryPersistence: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	now := time.Now().UTC().Truncate(time.Millisecond)
	value := 250.0
	for _, user := range []int64{42, 43} {
		if err := (&ni.HistoryRepository{DB: s.db, IncludeUDP: true}).AddUDP(context.Background(), ni.DurableUDPQualityPoint{NodeID: 7, UserID: user, Leg: "upload", ObservedAt: now, TransactionRTTMilliseconds: &value, Samples: 2}, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, role := range []string{"sudo", "full_access"} {
		request := httptest.NewRequest(http.MethodGet, "/api/network-intelligence/history?node_id=7&user_id=42", nil)
		request = request.WithContext(context.WithValue(request.Context(), adminContextKey, adminPrincipal{Role: role}))
		response := httptest.NewRecorder()
		s.handleNetworkIntelligenceHistory(response, request)
		if role == "sudo" {
			if response.Code != 403 {
				t.Fatal(response.Code)
			}
			continue
		}
		var result networkHistoryResponse
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || response.Code != 200 || len(result.Points) != 0 || len(result.UDPPoints) != 1 {
			t.Fatalf("status=%d body=%s err=%v", response.Code, response.Body, err)
		}
		point := result.UDPPoints[0]
		if point.UserID != 42 || point.Method != "udp_transaction_observation" || point.PacketLoss != nil || point.TransactionRTT == nil || *point.TransactionRTT != value || len(point.Findings) != 1 || point.Findings[0].Code != "high_udp_transaction_rtt" {
			t.Fatal(point)
		}
	}
}
