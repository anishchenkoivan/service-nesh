package main

import (
	"encoding/json"
	"flag"
	"os"
)

type Config struct {
	Port string `json:"port"`
}

func DefaultConfig() Config {
	return Config{Port: "8081"}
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

	if v := os.Getenv("EMAIL_PORT"); v != "" {
		cfg.Port = v
	}
	return cfg
}
