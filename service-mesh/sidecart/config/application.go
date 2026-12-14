package config

import (
	"fmt"
	"os"
	"time"
)

const (
	DefaultPort              = "8080"
	DefaultControlPlaneURL   = "http://localhost:8080"
	DefaultAppPort           = "8080"
	DefaultInboundPort       = "8444"
	DefaultOutboundPort      = "8443"
	DefaultNginxBinary       = "nginx"
	DefaultNginxPrefix       = "/etc/nginx"
	DefaultNginxConfPath     = "/etc/nginx/nginx.conf"
	DefaultHeartbeatInterval = 5 * time.Second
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
	// ServiceName is the service this sidecart fronts (SERVICE_NAME).
	ServiceName string
	// ManageAddress is the address the control plane uses to push config (MANAGE_ADDRESS).
	ManageAddress string
	// ServicePath is the address of the service for inbound mesh traffic (SERVICE_PATH).
	ServicePath string
	// ServicePort is the sidecart inbound listener port (SERVICE_PORT).
	ServicePort string
	// HeartbeatInterval is the lease heartbeat period (HEARTBEAT_INTERVAL).
	HeartbeatInterval time.Duration
}

func LoadApplicationConfig() (*ApplicationConfig, error) {
	cfg := &ApplicationConfig{
		Port:              envString("PORT", DefaultPort),
		ControlPlaneURL:   envString("CONTROL_PLANE_URL", DefaultControlPlaneURL),
		AppPort:           envString("APP_PORT", DefaultAppPort),
		InboundPort:       envString("INBOUND_PORT", DefaultInboundPort),
		OutboundPort:      envString("OUTBOUND_PORT", DefaultOutboundPort),
		NginxBinary:       envString("NGINX_BINARY", DefaultNginxBinary),
		NginxPrefix:       envString("NGINX_PREFIX", DefaultNginxPrefix),
		NginxConfPath:     envString("NGINX_CONF_PATH", DefaultNginxConfPath),
		ServiceName:       envString("SERVICE_NAME", ""),
		ManageAddress:     envString("MANAGE_ADDRESS", ""),
		ServicePath:       envString("SERVICE_PATH", ""),
		ServicePort:       envString("SERVICE_PORT", ""),
		HeartbeatInterval: envDuration("HEARTBEAT_INTERVAL", DefaultHeartbeatInterval),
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
	if a.ServiceName == "" {
		return fmt.Errorf("service name is empty")
	}
	if a.ManageAddress == "" {
		return fmt.Errorf("manage address is empty")
	}
	if a.ServicePath == "" {
		return fmt.Errorf("service path is empty")
	}
	if a.ServicePort == "" {
		return fmt.Errorf("service port is empty")
	}
	if a.HeartbeatInterval <= 0 {
		return fmt.Errorf("heartbeat interval must be positive")
	}
	return nil
}

func envString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
