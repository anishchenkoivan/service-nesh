package main

import (
	"encoding/json"
	"flag"
	"os"
)

type Config struct {
	Port            string `json:"port"`
	EmailServiceURL string `json:"email_service_url"`
}

func DefaultConfig() Config {
	return Config{
		Port:            "8080",
		EmailServiceURL: "http://localhost:8081",
	}
}

func LoadConfig() Config {
	cfg := DefaultConfig()

	configPath := flag.String("config", "", "path to JSON config file")
	flag.Parse()
	if *configPath != "" {
		data, err := os.ReadFile(*configPath)
		if err != nil {
			panic(err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			panic(err)
		}
	}

	if v := os.Getenv("NOTES_PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("EMAIL_SERVICE_URL"); v != "" {
		cfg.EmailServiceURL = v
	}
	return cfg
}
