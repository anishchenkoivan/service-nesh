// Package server implements the API generated from api/sidecart.yaml.
package server

import (
	"encoding/json"
	"net/http"

	"sidecart/internal/api"
)

// Server implements api.ServerInterface.
type Server struct{}

func NewServer() *Server {
	return &Server{}
}

// Config implements POST /config.
func (s *Server) Config(w http.ResponseWriter, r *http.Request) {
	var req api.SidecartConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// TODO: apply the outbound config and reconfigure proxying.

	w.WriteHeader(http.StatusOK)
}
