package main

import (
	"control-plane/internal/world"
	"control-plane/internal/world/repository"
	"log"
	"net/http"

	"control-plane/config"
	"control-plane/internal/api"
	"control-plane/internal/lease"
	leaseRepositoryImpl "control-plane/internal/lease/repository"
	"control-plane/internal/server"
)

func setup(applicationConfig *config.ApplicationConfig, controlPlaneConfig *config.ControlPlaneConfig) *server.Server {
	rulesRepository := repository.NewStaticRulesRepositoryWithConfig(&controlPlaneConfig.Rules)
	leaseRepository := leaseRepositoryImpl.NewInMemoryLeaseRepository()
	worldStateService := world.NewWorldStateService(rulesRepository, leaseRepository)
	leaseService := lease.NewLeaseService(leaseRepository, worldStateService)
	return server.NewServer(leaseService)
}

func main() {
	applicationConfig, controlPlaneConfig := config.LoadConfig()
	srv := setup(applicationConfig, controlPlaneConfig)
	handler := api.Handler(srv)

	log.Printf("control-plane listening on :%s", applicationConfig.Port)
	if err := http.ListenAndServe(":"+applicationConfig.Port, handler); err != nil {
		log.Fatal(err)
	}
}
