package repository

import (
	"control-plane/internal/world"
)

// StaticRulesRepository implements world.RulesRepository
type StaticRulesRepository struct{}

func NewStaticRulesRepository() *StaticRulesRepository {
	return &StaticRulesRepository{}
}

func (s *StaticRulesRepository) SetServiceRules(service string, rules world.ServiceRules) error {
	//TODO implement me
	panic("implement me")
}

func (s *StaticRulesRepository) GetServiceRules(service string) (world.ServiceRules, error) {
	//TODO implement me
	panic("implement me")
}
