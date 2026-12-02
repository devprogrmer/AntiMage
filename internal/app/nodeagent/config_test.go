package nodeagent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigMasterCertificateTrustPrecedence(t *testing.T) {
	t.Setenv("ANTIMAGE_NODE_MASTER_CERT_FILE", "")
	t.Setenv("SSL_CLIENT_CERT_FILE", "")
	t.Setenv("SSL_CERT_FILE", filepath.Join(t.TempDir(), "node.pem"))
	if cfg := LoadConfig(); cfg.MasterCertFile != cfg.CertFile {
		t.Fatalf("existing install bundle trust = %q, node cert = %q", cfg.MasterCertFile, cfg.CertFile)
	}
	t.Setenv("SSL_CLIENT_CERT_FILE", "legacy-master.pem")
	if got := LoadConfig().MasterCertFile; got != "legacy-master.pem" {
		t.Fatalf("legacy explicit client trust = %q", got)
	}
	t.Setenv("ANTIMAGE_NODE_MASTER_CERT_FILE", "explicit-master.pem")
	if got := LoadConfig().MasterCertFile; got != "explicit-master.pem" {
		t.Fatalf("explicit master trust = %q", got)
	}
}

func TestLoadConfigNetworkOptimizationIsDefaultOff(t *testing.T) {
	for _, value := range []string{"", "true", "false", "invalid"} {
		t.Setenv("ANTIMAGE_NETWORK_OPTIMIZATION_ENABLED", value)
		if got := LoadConfig().NetworkOptimizationEnabled; got != (value == "true") {
			t.Fatalf("optimization flag %q => %t", value, got)
		}
	}
}

func TestLoadConfigNetworkHistoryPersistenceIndependent(t *testing.T) {
	for _, parent := range []string{"false", "true"} {
		for _, value := range []string{"", "false", "true", "TRUE", "invalid"} {
			t.Setenv("ANTIMAGE_NETWORK_INTELLIGENCE_ENABLED", parent)
			t.Setenv("ANTIMAGE_NETWORK_HISTORY_PERSISTENCE", value)
			cfg := LoadConfig()
			if cfg.NetworkIntelligenceEnabled != (parent == "true") || cfg.NetworkHistoryPersistence != (value == "true" || value == "TRUE") {
				t.Fatalf("independent flags parent=%q history=%q: %+v", parent, value, cfg)
			}
		}
	}
}

func TestConfiguredNodeVersion(t *testing.T) {
	metadataPath := filepath.Join(t.TempDir(), ".binary-release.json")
	if err := os.WriteFile(metadataPath, []byte(`{"tag":"dev-ad4bf47"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		installMode string
		path        string
		fallback    string
		want        string
	}{
		{
			name:        "binary metadata is authoritative over a stale environment value",
			installMode: "binary",
			path:        metadataPath,
			fallback:    "dev-49d2da6",
			want:        "dev-ad4bf47",
		},
		{
			name:        "docker keeps its configured version",
			installMode: "docker",
			path:        metadataPath,
			fallback:    "container-version",
			want:        "container-version",
		},
		{
			name:        "binary falls back when metadata is missing",
			installMode: "binary",
			path:        filepath.Join(t.TempDir(), "missing.json"),
			fallback:    "dev",
			want:        "dev",
		},
		{
			name:        "empty fallback uses the safe default",
			installMode: "docker",
			fallback:    " ",
			want:        "dev",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := configuredNodeVersion(tt.installMode, tt.path, tt.fallback); got != tt.want {
				t.Fatalf("configuredNodeVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}
