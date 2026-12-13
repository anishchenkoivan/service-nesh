package main

import (
	"log"
	"net/http"

	"sidecart/config"
	"sidecart/internal/api"
	"sidecart/internal/server"
)

func setup(applicationConfig *config.ApplicationConfig) *server.Server {
	return server.NewServer()
}

func main() {
	applicationConfig := config.LoadConfig()
	srv := setup(applicationConfig)
	handler := api.Handler(srv)

	log.Printf("sidecart listening on :%s", applicationConfig.Port)
	if err := http.ListenAndServe(":"+applicationConfig.Port, handler); err != nil {
		log.Fatal(err)
	}
}
