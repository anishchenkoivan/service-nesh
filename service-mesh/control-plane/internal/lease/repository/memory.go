package repository

import (
	"control-plane/internal/model"
	"time"
	"uuid"
)

// InMemoryLeaseRepository implements lease.LeaseRepository
type InMemoryLeaseRepository struct {
}

func NewInMemoryLeaseRepository() *InMemoryLeaseRepository {
	return &InMemoryLeaseRepository{}
}

func (i *InMemoryLeaseRepository) AddLease(lease model.Lease) error {
	//TODO implement me
	panic("implement me")
}

func (i *InMemoryLeaseRepository) GetActiveLeases() ([]model.Lease, error) {
	//TODO implement me
	panic("implement me")
}

func (i *InMemoryLeaseRepository) GetLeaseById(id uuid.UUID) (model.Lease, error) {
	//TODO implement me
	panic("implement me")
}

func (i *InMemoryLeaseRepository) GetLeasesForService(serviceName string) ([]model.Lease, error) {
	//TODO implement me
	panic("implement me")
}

func (i *InMemoryLeaseRepository) DeleteLeaseById(id uuid.UUID) error {
	//TODO implement me
	panic("implement me")
}

func (i *InMemoryLeaseRepository) UpdateLeaseTimestamp(id uuid.UUID, newTimestamp time.Time) error {
	//TODO implement me
	panic("implement me")
}
