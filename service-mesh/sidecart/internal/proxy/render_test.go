package proxy

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"sidecart/config"
	"sidecart/internal/api"
)

var update = flag.Bool("update", false, "update golden files")

func testAppConfig() *config.ApplicationConfig {
	return &config.ApplicationConfig{
		OutboundPort: "8443",
		InboundPort:  "8444",
		AppPort:      "8080",
	}
}

func testSidecartConfig() api.SidecartConfig {
	return api.SidecartConfig{
		Outbound: []api.OutboundService{
			{
				ServiceName: "email-service",
				Instances: []api.OutboundServiceInstance{
					{Path: "http://email-service/emails", Port: "8444"},
					{Path: "http://email-service/emails", Port: "8445"},
				},
			},
			{
				ServiceName: "payments-service",
				Instances: []api.OutboundServiceInstance{
					{Path: "http://payments-service", Port: "8444"},
				},
			},
			{
				ServiceName: "empty-service",
				Instances:   []api.OutboundServiceInstance{},
			},
		},
	}
}

func TestRenderNginxConfig(t *testing.T) {
	model, err := buildModel(testAppConfig(), testSidecartConfig())
	if err != nil {
		t.Fatalf("buildModel: %v", err)
	}

	got, err := render(model)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	goldenPath := filepath.Join("testdata", "nginx.conf.golden")
	if *update {
		if err := os.WriteFile(goldenPath, got, 0o644); err != nil {
			t.Fatalf("write golden file: %v", err)
		}
		return
	}

	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("rendered config mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestBuildModelInvalidPath(t *testing.T) {
	cfg := testSidecartConfig()
	cfg.Outbound[0].Instances[0].Path = "not a url"

	if _, err := buildModel(testAppConfig(), cfg); err == nil {
		t.Fatal("expected error for invalid instance path")
	}
}
