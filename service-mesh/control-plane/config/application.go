package config

import (
	"fmt"
	"os"
)

const (
	DefaultPort                   = "8080"
	DefaultControlPlaneConfigPath = "config.yaml"
)

type ApplicationConfig struct {
	// Port is the TCP port the control plane HTTP server listens on (PORT).
	Port string
	// ControlPlaneConfigPath is the path to the control plane YAML config file (CONTROL_PLANE_CONFIG_PATH).
	ControlPlaneConfigPath string
}

func LoadApplicationConfig() (*ApplicationConfig, error) {
	cfg := &ApplicationConfig{
		Port:                   envString("PORT", DefaultPort),
		ControlPlaneConfigPath: envString("CONTROL_PLANE_CONFIG_PATH", DefaultControlPlaneConfigPath),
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
	if a.ControlPlaneConfigPath == "" {
		return fmt.Errorf("control plane config path is empty")
	}
	return nil
}

func envString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
