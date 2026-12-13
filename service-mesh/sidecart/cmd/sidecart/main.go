package main

import (
	"log"
	"os"

	"sidecart/internal/api"
)

func main() {
	controlPlaneURL := os.Getenv("CONTROL_PLANE_URL")
	if controlPlaneURL == "" {
		controlPlaneURL = "http://localhost:8080"
	}

	client, err := api.NewClientWithResponses(controlPlaneURL)
	if err != nil {
		log.Fatalf("creating control-plane client: %v", err)
	}

	// TODO: register the sidecart's service with the control plane, then
	// proxy traffic between the service and its peers.
	_ = client

	log.Printf("sidecart ready, control plane: %s", controlPlaneURL)
}
