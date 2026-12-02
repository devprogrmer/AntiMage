//go:build linux

package nodeagent

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	nodeapp "github.com/antimage/antimage/internal/app/node"
	nodev1 "github.com/antimage/antimage/internal/proto/node/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// Actual service-manager lifecycle, separate from the socket-adapter recovery
// fixture. No permanent unit, host networking mutation, or VPN rule is created.
func TestNetworkIntelligenceSystemdNodeFlagRecovery(t *testing.T) {
	binary := os.Getenv("ANTIMAGE_NI_SYSTEMD_NODE")
	if binary == "" {
		t.Skip("requires actual node binary in the disposable systemd guest")
	}
	if os.Geteuid() != 0 {
		t.Fatal("requires root in the disposable guest")
	}
	if _, err := os.Stat("/run/antimage-disposable-network-lab"); err != nil {
		t.Fatal("refusing service operations outside the disposable guest")
	}
	pid1, err := os.ReadFile("/proc/1/comm")
	if err != nil || strings.TrimSpace(string(pid1)) != "systemd" {
		t.Fatalf("expected isolated systemd PID1: %q %v", pid1, err)
	}
	binary, err = filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cert, key, err := nodeapp.GenerateCertificate("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "cert.key")
	if err := os.WriteFile(certPath, []byte(cert), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, []byte(key), 0600); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	pair, err := tls.X509KeyPair([]byte(cert), []byte(key))
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(cert)) {
		t.Fatal("fixture certificate rejected")
	}
	connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS12, RootCAs: roots, Certificates: []tls.Certificate{pair},
	})))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	runtime := nodev1.NewNodeRuntimeServiceClient(connection)
	control := nodev1.NewNodeControlServiceClient(connection)
	unit := fmt.Sprintf("antimage-ni-lab-%d-%d.service", os.Getpid(), time.Now().UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	run := func(name string, args ...string) string {
		t.Helper()
		output, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("disposable service command %s failed: %v: %s", name, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	loadState := func() string {
		t.Helper()
		output, err := exec.CommandContext(ctx, "systemctl", "show", unit, "--property=LoadState", "--value").CombinedOutput()
		state := strings.TrimSpace(string(output))
		// A missing unit may carry a nonzero exit status. Only its exact
		// structured state is accepted; connection/permission errors still fail.
		if err != nil && state != "not-found" {
			t.Fatalf("cannot query disposable unit state: %v: %s", err, output)
		}
		return state
	}
	// Unique transient names and an explicit existence check prohibit taking
	// over any service that predates this fixture.
	if state := loadState(); state != "not-found" {
		t.Fatalf("refusing to reuse service %s: %s", unit, state)
	}
	t.Cleanup(func() {
		cleanup, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = exec.CommandContext(cleanup, "systemctl", "stop", unit).Run()
		_ = exec.CommandContext(cleanup, "systemctl", "reset-failed", unit).Run()
	})
	for _, enabled := range []bool{true, false, true} {
		args := []string{"--unit=" + unit, "--collect", "--property=UMask=0077", "--property=Restart=no", "--property=TimeoutStopSec=10s"}
		for _, env := range []string{
			"SERVICE_HOST=127.0.0.1", "SERVICE_PORT=" + strconv.Itoa(port),
			"ANTIMAGE_NODE_NAME=disposable-systemd-recovery", "ANTIMAGE_NODE_DATA_DIR=" + filepath.Join(dir, "data"),
			"ANTIMAGE_DATA_DIR=" + filepath.Join(dir, "data"), "ANTIMAGE_NODE_APP_DIR=" + filepath.Join(dir, "app"),
			"SSL_CERT_FILE=" + certPath, "SSL_KEY_FILE=" + keyPath, "ANTIMAGE_NODE_MASTER_CERT_FILE=" + certPath,
			"ANTIMAGE_NETWORK_INTELLIGENCE_ENABLED=" + strconv.FormatBool(enabled),
			"ANTIMAGE_NETWORK_HISTORY_PERSISTENCE=false", "ANTIMAGE_NETWORK_OPTIMIZATION_ENABLED=false",
		} {
			args = append(args, "--setenv="+env)
		}
		run("systemd-run", append(args, binary)...)
		ready := false
		for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
			probe, done := context.WithTimeout(ctx, 300*time.Millisecond)
			_, err := control.Hello(probe, &nodev1.HelloRequest{})
			done()
			if err == nil {
				ready = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !ready {
			t.Fatal("actual node service did not reach authenticated readiness")
		}
		probe, done := context.WithTimeout(ctx, 2*time.Second)
		snapshot, err := runtime.Metrics(probe, &nodev1.MetricsRequest{IncludeRuntime: true, IncludeNetworkIntelligence: true})
		done()
		if err != nil {
			t.Fatal(err)
		}
		raw := snapshot.GetNetworkIntelligenceJson()
		if enabled {
			var state struct {
				Version int   `json:"version"`
				Flows   []any `json:"flows"`
			}
			if raw == "" || json.Unmarshal([]byte(raw), &state) != nil || state.Version != 1 || state.Flows == nil || len(state.Flows) != 0 {
				t.Fatal("fresh service resurrected flow state or failed telemetry")
			}
		} else if raw != "" {
			t.Fatal("disabled service still exposed network telemetry")
		}
		if pid, err := strconv.Atoi(run("systemctl", "show", unit, "--property=MainPID", "--value")); err != nil || pid <= 1 {
			t.Fatal("node was not owned by an actual systemd service")
		}
		run("systemctl", "stop", unit)
		probe, done = context.WithTimeout(ctx, 300*time.Millisecond)
		_, err = runtime.Metrics(probe, &nodev1.MetricsRequest{IncludeNetworkIntelligence: true})
		done()
		if err == nil {
			t.Fatal("stopped node still returned telemetry")
		}
		// --collect must fully remove the transient unit before reusing its own
		// name. Do not mask a failed/uncollected service with a new start.
		for deadline := time.Now().Add(5 * time.Second); ; {
			if loadState() == "not-found" {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("transient unit not collected after stop")
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}
