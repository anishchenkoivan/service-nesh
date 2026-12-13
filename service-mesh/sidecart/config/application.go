package config

import (
	"fmt"
	"os"
)

const (
	DefaultPort            = "8080"
	DefaultControlPlaneURL = "http://localhost:8080"
)

type ApplicationConfig struct {
	// Port is the TCP port the sidecart HTTP server listens on (PORT).
	Port string
	// ControlPlaneURL is the base URL of the control plane (CONTROL_PLANE_URL).
	ControlPlaneURL string
}

func LoadApplicationConfig() (*ApplicationConfig, error) {
	cfg := &ApplicationConfig{
		Port:            envString("PORT", DefaultPort),
		ControlPlaneURL: envString("CONTROL_PLANE_URL", DefaultControlPlaneURL),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid application config: %w", err)
	}

	return cfg, nil
}

func (a *ApplicationConfig) Validate() error {
	if a == nil {
		return fmt.Errorf("application config is nil")
	}
	if a.ControlPlaneURL == "" {
		return fmt.Errorf("control plane url is empty")
	}
	return nil
}

func envString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
