package repository

import (
	"control-plane/internal/lease"
	"control-plane/internal/model"
	"time"
	"uuid"
)

// InMemoryLeaseRepository implements lease.LeaseRepository
type InMemoryLeaseRepository struct {
	leasesById      map[uuid.UUID]*model.Lease
	leasesByService map[string][]*model.Lease
}

func NewInMemoryLeaseRepository() *InMemoryLeaseRepository {
	return &InMemoryLeaseRepository{
		leasesById:      make(map[uuid.UUID]*model.Lease),
		leasesByService: make(map[string][]*model.Lease),
	}
}

func (i *InMemoryLeaseRepository) AddLease(lease *model.Lease) error {
	i.leasesById[lease.Id] = lease
	service := lease.Service
	i.leasesByService[service] = append(i.leasesByService[service], lease)
	return nil
}

func (i *InMemoryLeaseRepository) GetLeaseById(id uuid.UUID) (model.Lease, error) {
	return *i.leasesById[id], nil
}

func (i *InMemoryLeaseRepository) GetLeasesForService(serviceName string) ([]model.Lease, error) {
	services := i.leasesByService[serviceName]
	copiedServices := make([]model.Lease, len(services))
	for i, service := range services {
		copiedServices[i] = *service
	}
	return copiedServices, nil
}

func (i *InMemoryLeaseRepository) DeleteLeaseById(id uuid.UUID) error {
	delete(i.leasesById, id)
	return nil
}

func (i *InMemoryLeaseRepository) UpdateLeaseTimestamp(id uuid.UUID, newTimestamp time.Time) error {
	existingLease, ok := i.leasesById[id]
	if !ok {
		return lease.LeaseNotFoundError
	}
	existingLease.IssuedAt = newTimestamp
	return nil
}
