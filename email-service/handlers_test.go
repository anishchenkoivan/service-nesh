package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendEmail(t *testing.T) {
	srv := httptest.NewServer(routes(NewSender()))
	defer srv.Close()

	// Health check.
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("healthz: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", resp.StatusCode)
	}

	// Valid email request.
	req := EmailRequest{
		Event: "created",
		Note:  Note{ID: "1", Title: "hello", Content: "world"},
		To:    "user@example.com",
	}
	body, _ := json.Marshal(req)
	resp, err = http.Post(srv.URL+"/emails", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post email: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		t.Fatalf("send status = %d, want 200 (body: %s)", resp.StatusCode, data)
	}

	// Invalid body.
	resp, err = http.Post(srv.URL+"/emails", "application/json", bytes.NewReader([]byte("not json")))
	if err != nil {
		t.Fatalf("post invalid email: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid body status = %d, want 400", resp.StatusCode)
	}
}
