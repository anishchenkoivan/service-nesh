package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

type API struct {
	repo  NoteRepository
	email *EmailClient
}

func NewAPI(repo NoteRepository, email *EmailClient) *API {
	return &API{repo: repo, email: email}
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", a.listNotes)
	mux.HandleFunc("POST /notes", a.createNote)
	mux.HandleFunc("GET /notes/{id}", a.getNote)
	mux.HandleFunc("PUT /notes/{id}", a.updateNote)
	mux.HandleFunc("DELETE /notes/{id}", a.deleteNote)
	mux.HandleFunc("POST /notes/{id}/send", a.sendNote)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (a *API) listNotes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.repo.List())
}

func (a *API) getNote(w http.ResponseWriter, r *http.Request) {
	note, err := a.repo.Get(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (a *API) createNote(w http.ResponseWriter, r *http.Request) {
	var note Note
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := a.repo.Create(note)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.email.Notify(EventCreated, created)
	writeJSON(w, http.StatusCreated, created)
}

func (a *API) updateNote(w http.ResponseWriter, r *http.Request) {
	var note Note
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := a.repo.Update(r.PathValue("id"), note)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.email.Notify(EventUpdated, updated)
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) deleteNote(w http.ResponseWriter, r *http.Request) {
	err := a.repo.Delete(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) sendNote(w http.ResponseWriter, r *http.Request) {
	note, err := a.repo.Get(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	a.email.Notify(EventSend, note)
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "sent"})
}
