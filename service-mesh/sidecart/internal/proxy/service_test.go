package proxy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"sidecart/internal/api"
)

func requireNginx(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("nginx"); err != nil {
		t.Skip("nginx binary not available")
	}
}

func TestApplyConfig(t *testing.T) {
	requireNginx(t)

	prefix := t.TempDir()
	appConfig := testAppConfig()
	appConfig.NginxBinary = "nginx"
	appConfig.NginxPrefix = prefix
	appConfig.NginxConfPath = filepath.Join(prefix, "nginx.conf")

	manager := NewNginxManagerService(appConfig)
	defer manager.Stop()

	cfg := api.SidecartConfig{
		Outbound: []api.OutboundService{
			{
				ServiceName: "email-service",
				Instances: []api.OutboundServiceInstance{
					{Path: "http://localhost/emails", Port: "18080"},
					{Path: "http://localhost/emails", Port: "18081"},
				},
			},
		},
	}

	if err := manager.ApplyConfig(cfg); err != nil {
		t.Fatalf("ApplyConfig: %v", err)
	}
	if _, err := os.Stat(appConfig.NginxConfPath); err != nil {
		t.Fatalf("nginx conf not written: %v", err)
	}

	scaled := cfg
	scaled.Outbound[0].Instances = append(scaled.Outbound[0].Instances, api.OutboundServiceInstance{
		Path: "http://localhost/emails",
		Port: "18082",
	})
	if err := manager.ApplyConfig(scaled); err != nil {
		t.Fatalf("ApplyConfig after scale: %v", err)
	}
}
