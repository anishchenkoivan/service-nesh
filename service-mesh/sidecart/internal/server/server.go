// Package server implements the API generated from api/sidecart.yaml.
package server

import (
	"encoding/json"
	"net/http"

	"sidecart/internal/api"
	"sidecart/internal/proxy"
)

// Server implements api.ServerInterface.
type Server struct {
	nginxManager *proxy.NginxManagerService
}

func NewServer(nginxManager *proxy.NginxManagerService) *Server {
	return &Server{nginxManager: nginxManager}
}

// Config implements POST /config.
func (s *Server) Config(w http.ResponseWriter, r *http.Request) {
	var req api.SidecartConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.nginxManager.ApplyConfig(req); err != nil {
		http.Error(w, "apply config: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
