package world

import (
	"context"
	"control-plane/internal/api"
	"control-plane/internal/control"
	"control-plane/internal/model"
	"uuid"
)

// LeaseReader is subset of lease.LeaseRepository
type LeaseReader interface {
	GetLeaseById(id uuid.UUID) (model.Lease, error)
	GetLeasesForService(serviceName string) ([]model.Lease, error)
}

type WorldStateService struct {
	rules           RulesRepository
	leaseRepository LeaseReader
	clientsCache    map[uuid.UUID]*control.SidecartClient
}

func NewWorldStateService(rulesRepository RulesRepository, leaseRepository LeaseReader) *WorldStateService {
	return &WorldStateService{
		rules:           rulesRepository,
		leaseRepository: leaseRepository,
		clientsCache:    make(map[uuid.UUID]*control.SidecartClient),
	}
}

func (wss *WorldStateService) AddServiceInstance(lease *model.Lease) error {
	// Send config to the new service
	client := wss.getClient(lease.Id)
	// TODO: call serviceRules once and pass to each function separately
	existingServiceRules, err := wss.rules.GetServiceRules(lease.Service)
	if err != nil {
		return err
	}
	outboundServices, err := wss.getOutboundServices(lease.Service)
	config := api.SidecartConfig{
		Outbound: outboundServices,
	}
	err = client.ApplyConfig(context.Background(), config)
	if err != nil {
		return err
	}

	// Send config to the upstream services
	inboundServices := existingServiceRules.InboundServices
	for _, inboundService := range inboundServices {
		_ = wss.updateServiceConfig(inboundService)
	}
	return nil
}

func (wss *WorldStateService) updateServiceConfig(serviceName string) error {
	instances, err := wss.leaseRepository.GetLeasesForService(serviceName)
	if err != nil {
		return err
	}
	outboundServices, err := wss.getOutboundServices(serviceName)
	if err != nil {
		return err
	}
	config := api.SidecartConfig{
		Outbound: outboundServices,
	}
	for _, instance := range instances {
		// TODO: Make it asynchronous
		client := wss.getClient(instance.Id)
		_ = client.ApplyConfig(context.Background(), config)
	}
	return nil
}

func (wss *WorldStateService) getOutboundServices(serviceName string) (outboundServices []api.OutboundService, err error) {
	serviceRules, err := wss.rules.GetServiceRules(serviceName)
	if err != nil {
		return nil, err
	}
	for _, serviceEntry := range serviceRules.OutboundServices {
		serviceLeases, err := wss.leaseRepository.GetLeasesForService(serviceEntry)
		if err != nil {
			return nil, err
		}

		serviceInstances := make([]api.OutboundServiceInstance, 0)
		for _, l := range serviceLeases {
			serviceInstances = append(serviceInstances, api.OutboundServiceInstance{
				Path: l.ServicePath,
				Port: l.ServicePort,
			})
		}

		service := api.OutboundService{
			ServiceName: serviceEntry,
			Instances:   serviceInstances,
		}
		outboundServices = append(outboundServices, service)
	}
	return
}

func (wss *WorldStateService) getClient(id uuid.UUID) *control.SidecartClient {
	res, ok := wss.clientsCache[id]
	if !ok {
		manageUrl, err := wss.leaseRepository.GetLeaseById(id)
		if err != nil {
			return nil
		}
		client, err := control.NewSidecartClient(manageUrl.ManageAddress)
		if err != nil {
			return nil
		}
		wss.clientsCache[id] = client
		return client
	}
	return res
}
