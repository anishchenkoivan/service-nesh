package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	"uuid"

	"sidecart/config"
	"sidecart/internal/api"
)

const (
	maxBackoff     = 30 * time.Second
	initialBackoff = time.Second
	requestTimeout = 5 * time.Second
)

type Agent struct {
	appConfig *config.ApplicationConfig
	client    *api.ClientWithResponses
}

func NewAgent(appConfig *config.ApplicationConfig) (*Agent, error) {
	client, err := api.NewClientWithResponses(
		appConfig.ControlPlaneURL,
		api.WithHTTPClient(&http.Client{Timeout: requestTimeout}),
	)
	if err != nil {
		return nil, fmt.Errorf("create control plane client: %w", err)
	}
	return &Agent{appConfig: appConfig, client: client}, nil
}

func (a *Agent) Run(ctx context.Context) {
	backoff := initialBackoff
	for {
		leaseId, err := a.register(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("registration with control plane failed: %v", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			if backoff < maxBackoff {
				backoff *= 2
			}
			continue
		}

		backoff = initialBackoff
		log.Printf("registered with control plane, lease %s", leaseId)
		a.heartbeatLoop(ctx, leaseId)
		if ctx.Err() != nil {
			return
		}
	}
}

func (a *Agent) register(ctx context.Context) (uuid.UUID, error) {
	resp, err := a.client.RegisterWithResponse(ctx, api.RegisterJSONRequestBody{
		Service:       a.appConfig.ServiceName,
		ManageAddress: a.appConfig.ManageAddress,
		ServicePath:   a.appConfig.ServicePath,
		ServicePort:   a.appConfig.ServicePort,
	})
	if err != nil {
		return uuid.UUID{}, err
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil || resp.JSON200.Id == nil {
		return uuid.UUID{}, fmt.Errorf("unexpected status %s", resp.Status())
	}
	return *resp.JSON200.Id, nil
}

func (a *Agent) heartbeatLoop(ctx context.Context, leaseId uuid.UUID) {
	ticker := time.NewTicker(a.appConfig.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := a.heartbeat(ctx, leaseId); err != nil {
				log.Printf("heartbeat failed (%v), re-registering", err)
				return
			}
		}
	}
}

func (a *Agent) heartbeat(ctx context.Context, leaseId uuid.UUID) error {
	body, err := json.Marshal(api.HeartbeatRequest{Id: leaseId})
	if err != nil {
		return fmt.Errorf("marshal heartbeat request: %w", err)
	}
	resp, err := a.client.HeartbeatWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("unexpected status %s", resp.Status())
	}
	return nil
}
