package main

import (
	"log"
	"net/http"

	"control-plane/internal/api"
	"control-plane/internal/server"
)

func main() {
	srv := server.New()
	handler := api.Handler(srv)

	log.Println("control-plane listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
