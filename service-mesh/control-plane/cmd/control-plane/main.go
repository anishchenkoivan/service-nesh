package main

import (
	"log"
	"net/http"

	"control-plane/config"
	"control-plane/internal/api"
	"control-plane/internal/lease"
	"control-plane/internal/lease/repository"
	"control-plane/internal/server"
)

func setup(applicationConfig *config.ApplicationConfig, controlPlaneConfig *config.ControlPlaneConfig) *server.Server {
	leaseRepository := repository.NewInMemoryLeaseRepository()
	leaseService := lease.NewLeaseService(leaseRepository)
	return server.NewServer(leaseService)
}

func main() {
	applicationConfig, controlPlaneConfig := config.LoadConfig()
	srv := setup(applicationConfig, controlPlaneConfig)
	handler := api.Handler(srv)

	log.Println("control-plane listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
