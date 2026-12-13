package control

import (
	"context"
	"fmt"
	"net/http"

	"control-plane/internal/api"
)

// SidecartClient is a client for a sidecart's API, generated from api/sidecart.yaml.
type SidecartClient struct {
	client *api.ClientWithResponses
}

func NewSidecartClient(address string) (*SidecartClient, error) {
	client, err := api.NewClientWithResponses("http://" + address)
	if err != nil {
		return nil, fmt.Errorf("creating sidecart client: %w", err)
	}
	return &SidecartClient{client: client}, nil
}

// ApplyConfig pushes a new config to the sidecart.
func (s *SidecartClient) ApplyConfig(ctx context.Context, cfg api.SidecartConfig) error {
	resp, err := s.client.ConfigWithResponse(ctx, cfg)
	if err != nil {
		return fmt.Errorf("applying config: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("applying config: unexpected status %s", resp.Status())
	}
	return nil
}
