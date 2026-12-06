package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	// Email URL points nowhere: notification failures must not break the API.
	api := NewAPI(NewInMemoryNoteRepository(), NewEmailClient("http://127.0.0.1:1"))
	srv := httptest.NewServer(api.Routes())
	t.Cleanup(srv.Close)
	return srv
}

func doRequest(t *testing.T, method, url string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, data
}

func unmarshalNote(t *testing.T, data []byte) Note {
	t.Helper()
	var note Note
	if err := json.Unmarshal(data, &note); err != nil {
		t.Fatalf("unmarshal note: %v (body: %s)", err, data)
	}
	return note
}

// TestNotesCRUD exercises the full lifecycle against a running HTTP server.
func TestNotesCRUD(t *testing.T) {
	srv := newTestServer(t)

	// Health check.
	if status, _ := doRequest(t, http.MethodGet, srv.URL+"/healthz", nil); status != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", status)
	}

	// Create.
	status, data := doRequest(t, http.MethodPost, srv.URL+"/notes", Note{Title: "hello", Content: "world"})
	if status != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", status)
	}
	created := unmarshalNote(t, data)
	if created.ID == "" {
		t.Fatal("created note has no id")
	}

	// Get by id.
	status, data = doRequest(t, http.MethodGet, srv.URL+"/notes/"+created.ID, nil)
	if status != http.StatusOK {
		t.Fatalf("get status = %d, want 200", status)
	}
	if got := unmarshalNote(t, data); got.Title != "hello" || got.Content != "world" {
		t.Fatalf("get note = %+v, want title=hello content=world", got)
	}

	// List.
	status, data = doRequest(t, http.MethodGet, srv.URL+"/notes", nil)
	if status != http.StatusOK {
		t.Fatalf("list status = %d, want 200", status)
	}
	var notes []Note
	if err := json.Unmarshal(data, &notes); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(notes) != 1 {
		t.Fatalf("list returned %d notes, want 1", len(notes))
	}

	// Update.
	status, data = doRequest(t, http.MethodPut, srv.URL+"/notes/"+created.ID,
		Note{Title: "updated", Content: "content"})
	if status != http.StatusOK {
		t.Fatalf("update status = %d, want 200", status)
	}
	if got := unmarshalNote(t, data); got.Title != "updated" {
		t.Fatalf("update note = %+v, want title=updated", got)
	}

	// Send via email-service endpoint (delivery is simulated, only status matters).
	status, _ = doRequest(t, http.MethodPost, srv.URL+"/notes/"+created.ID+"/send", nil)
	if status != http.StatusAccepted {
		t.Fatalf("send status = %d, want 202", status)
	}

	// Delete.
	status, _ = doRequest(t, http.MethodDelete, srv.URL+"/notes/"+created.ID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", status)
	}
	if status, _ = doRequest(t, http.MethodGet, srv.URL+"/notes/"+created.ID, nil); status != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want 404", status)
	}
}
