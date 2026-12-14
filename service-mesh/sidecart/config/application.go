package config

import (
	"fmt"
	"os"
)

const (
	DefaultPort            = "8080"
	DefaultControlPlaneURL = "http://localhost:8080"
	DefaultAppPort         = "8080"
	DefaultInboundPort     = "8444"
	DefaultOutboundPort    = "8443"
	DefaultNginxBinary     = "nginx"
	DefaultNginxPrefix     = "/etc/nginx"
	DefaultNginxConfPath   = "/etc/nginx/nginx.conf"
)

type ApplicationConfig struct {
	// Port is the TCP port the sidecart HTTP server listens on (PORT).
	Port string
	// ControlPlaneURL is the base URL of the control plane (CONTROL_PLANE_URL).
	ControlPlaneURL string
	// AppPort is the port of the local app the sidecart proxies inbound traffic to (APP_PORT).
	AppPort string
	// InboundPort is the sidecart inbound listener port (INBOUND_PORT).
	InboundPort string
	// OutboundPort is the sidecart outbound listener port (OUTBOUND_PORT).
	OutboundPort string
	// NginxBinary is the nginx executable (NGINX_BINARY).
	NginxBinary string
	// NginxPrefix is the nginx prefix directory for logs and relative paths (NGINX_PREFIX).
	NginxPrefix string
	// NginxConfPath is the managed nginx config file (NGINX_CONF_PATH).
	NginxConfPath string
}

func LoadApplicationConfig() (*ApplicationConfig, error) {
	cfg := &ApplicationConfig{
		Port:            envString("PORT", DefaultPort),
		ControlPlaneURL: envString("CONTROL_PLANE_URL", DefaultControlPlaneURL),
		AppPort:         envString("APP_PORT", DefaultAppPort),
		InboundPort:     envString("INBOUND_PORT", DefaultInboundPort),
		OutboundPort:    envString("OUTBOUND_PORT", DefaultOutboundPort),
		NginxBinary:     envString("NGINX_BINARY", DefaultNginxBinary),
		NginxPrefix:     envString("NGINX_PREFIX", DefaultNginxPrefix),
		NginxConfPath:   envString("NGINX_CONF_PATH", DefaultNginxConfPath),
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
	if a.AppPort == "" {
		return fmt.Errorf("app port is empty")
	}
	if a.InboundPort == "" {
		return fmt.Errorf("inbound port is empty")
	}
	if a.OutboundPort == "" {
		return fmt.Errorf("outbound port is empty")
	}
	if a.NginxBinary == "" {
		return fmt.Errorf("nginx binary is empty")
	}
	if a.NginxPrefix == "" {
		return fmt.Errorf("nginx prefix is empty")
	}
	if a.NginxConfPath == "" {
		return fmt.Errorf("nginx conf path is empty")
	}
	return nil
}

func envString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
