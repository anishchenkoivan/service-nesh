package main

import (
	"log"
	"net/http"
)

func main() {
	cfg := LoadConfig()

	repo := NewInMemoryNoteRepository()
	api := NewAPI(repo, NewEmailClient(cfg.EmailServiceURL))

	log.Printf("notes-service listening on :%s, email-service at %s", cfg.Port, cfg.EmailServiceURL)
	if err := http.ListenAndServe(":"+cfg.Port, api.Routes()); err != nil {
		log.Fatal(err)
	}
}
