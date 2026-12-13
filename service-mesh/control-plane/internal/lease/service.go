package lease

import (
	"control-plane/internal/api"
	"control-plane/internal/model"
	"control-plane/internal/world"
	"time"
	"uuid"
)

type LeaseService struct {
	leaseRepository   LeaseRepository
	worldStateService *world.WorldStateService
}

func NewLeaseService(leaseRepository LeaseRepository, wss *world.WorldStateService) *LeaseService {
	return &LeaseService{
		leaseRepository:   leaseRepository,
		worldStateService: wss,
	}
}

func (s *LeaseService) IssueFirstLease(request api.RegisterRequest) (*model.Lease, error) {
	lease := model.Lease{
		Id:            uuid.NewV4(),
		Service:       request.Service,
		ServicePath:   request.ServicePath,
		ServicePort:   request.ServicePort,
		ManageAddress: request.ManageAddress,
		IssuedAt:      time.Now(),
	}

	err := s.leaseRepository.AddLease(lease)
	if err != nil {
		return nil, err
	}
	err = s.worldStateService.AddServiceInstance(lease)
	if err != nil {
		return nil, err
	}
	// TODO: schedule cleanup
	return &lease, err
}

func (s *LeaseService) ProlongLease(request api.HeartbeatRequest) error {
	return s.leaseRepository.UpdateLeaseTimestamp(request.Id, time.Now())
}
