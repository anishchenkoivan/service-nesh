package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type ServiceRulesEntry struct {
	InboundServices []string `yaml:"inbound-services"`
}

type ServiceRulesConfig struct {
	Services map[string]ServiceRulesEntry `yaml:"services"`
}

type ControlPlaneConfig struct {
	Rules ServiceRulesConfig `yaml:"rules"`
}

func LoadControlPlaneConfig(path string) (*ControlPlaneConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file %q: %w", path, err)
	}

	var cfg ControlPlaneConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config in %q: %w", path, err)
	}

	return &cfg, nil
}

func (c *ControlPlaneConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("config is nil")
	}
	for service, entry := range c.Rules.Services {
		if service == "" {
			return fmt.Errorf("rules.services contains an entry with an empty service name")
		}
		if len(entry.InboundServices) == 0 {
			return fmt.Errorf("rules.services[%q] has no inbound-services", service)
		}
	}
	return nil
}
