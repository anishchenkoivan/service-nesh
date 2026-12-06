package main

import (
	"log"
	"net/http"
)

func main() {
	cfg := LoadConfig()

	log.Printf("email-service listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, routes(NewSender())); err != nil {
		log.Fatal(err)
	}
}
