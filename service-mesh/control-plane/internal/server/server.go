// Package server implements the API generated from api/control-plane.yaml.
package server

import (
	"control-plane/internal/lease"
	"encoding/json"
	"net/http"

	"control-plane/internal/api"
)

// Server implements api.ServerInterface.
type Server struct {
	leaseService lease.LeaseService
}

// New returns a Server with its dependencies wired up.
func New(service lease.LeaseService) *Server {
	return &Server{
		leaseService: service,
	}
}

// Register implements POST /register.
func (s *Server) Register(w http.ResponseWriter, r *http.Request) {
	var req api.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	issuedLease, err := s.leaseService.IssueFirstLease(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := api.LeaseResponse{
		Id: &issuedLease.Id,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNotImplemented)
}

// Heartbeat implements POST /heartbeat.
func (s *Server) Heartbeat(w http.ResponseWriter, r *http.Request) {
	var req api.HeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// TODO: prolong the lease for req.Id.
	w.WriteHeader(http.StatusNotImplemented)
}
