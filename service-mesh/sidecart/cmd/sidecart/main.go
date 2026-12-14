package main

import (
	"context"
	"log"
	"net"
	"net/http"

	"sidecart/config"
	"sidecart/internal/agent"
	"sidecart/internal/api"
	"sidecart/internal/proxy"
	"sidecart/internal/server"
)

func setup(applicationConfig *config.ApplicationConfig) *server.Server {
	return server.NewServer(proxy.NewNginxManagerService(applicationConfig))
}

func main() {
	applicationConfig := config.LoadConfig()
	srv := setup(applicationConfig)
	handler := api.Handler(srv)

	ln, err := net.Listen("tcp", ":"+applicationConfig.Port)
	if err != nil {
		log.Fatal(err)
	}

	ag, err := agent.NewAgent(applicationConfig)
	if err != nil {
		log.Fatal(err)
	}
	go ag.Run(context.Background())

	log.Printf("sidecart listening on :%s", applicationConfig.Port)
	if err := http.Serve(ln, handler); err != nil {
		log.Fatal(err)
	}
}
