package repository

import (
	"control-plane/config"
	"control-plane/internal/world"
)

// StaticRulesRepository implements world.RulesRepository
type StaticRulesRepository struct {
	rules map[string]*world.ServiceRules
}

func NewStaticRulesRepositoryWithConfig(config *config.ServiceRulesConfig) *StaticRulesRepository {
	rules := make(map[string]*world.ServiceRules)

	for service, configRules := range config.Services {
		currentRules := getOrInit(rules, service)
		for _, inbound := range configRules.InboundServices {
			currentRules.InboundServices = append(currentRules.InboundServices, inbound)
			inboundConfig := getOrInit(rules, inbound)
			inboundConfig.OutboundServices = append(inboundConfig.OutboundServices, service)
		}
	}

	return &StaticRulesRepository{
		rules: rules,
	}
}

func getOrInit(rulesMap map[string]*world.ServiceRules, service string) *world.ServiceRules {
	currentRules, ok := rulesMap[service]
	if !ok {
		currentRules = &world.ServiceRules{
			InboundServices:  make([]string, 0),
			OutboundServices: make([]string, 0),
		}
		rulesMap[service] = currentRules
	}
	return currentRules
}

func (s *StaticRulesRepository) SetServiceRules(service string, rules *world.ServiceRules) error {
	panic("Not supported for static rules")
}

func (s *StaticRulesRepository) GetServiceRules(service string) (world.ServiceRules, error) {
	return *s.rules[service], nil
}
