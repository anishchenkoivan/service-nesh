package lease

import (
	"control-plane/internal/model"
	"errors"
	"time"
	"uuid"
)

type LeaseRepository interface {
	AddLease(lease *model.Lease) error
	GetLeaseById(id uuid.UUID) (model.Lease, error)
	GetLeasesForService(serviceName string) ([]model.Lease, error)
	DeleteLeaseById(id uuid.UUID) error
	UpdateLeaseTimestamp(id uuid.UUID, newTimestamp time.Time) error
}

var LeaseNotFoundError = errors.New("lease not found")
