package world

type RulesRepository interface {
	SetServiceRules(service string, rules *ServiceRules) error
	GetServiceRules(service string) (ServiceRules, error)
}
