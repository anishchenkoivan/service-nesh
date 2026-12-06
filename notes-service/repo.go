package main

import (
	"errors"
	"fmt"
	"sync"
)

var ErrNotFound = errors.New("note not found")

type NoteRepository interface {
	List() []Note
	Get(id string) (Note, error)
	Create(note Note) (Note, error)
	Update(id string, note Note) (Note, error)
	Delete(id string) error
}

type InMemoryNoteRepository struct {
	mu     sync.RWMutex
	notes  map[string]Note
	nextID int
}

func NewInMemoryNoteRepository() *InMemoryNoteRepository {
	return &InMemoryNoteRepository{notes: make(map[string]Note)}
}

func (r *InMemoryNoteRepository) List() []Note {
	r.mu.RLock()
	defer r.mu.RUnlock()
	notes := make([]Note, 0, len(r.notes))
	for _, n := range r.notes {
		notes = append(notes, n)
	}
	return notes
}

func (r *InMemoryNoteRepository) Get(id string) (Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.notes[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	return n, nil
}

func (r *InMemoryNoteRepository) Create(note Note) (Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	note.ID = fmt.Sprintf("%d", r.nextID)
	r.notes[note.ID] = note
	return note, nil
}

func (r *InMemoryNoteRepository) Update(id string, note Note) (Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return Note{}, ErrNotFound
	}
	note.ID = id
	r.notes[id] = note
	return note, nil
}

func (r *InMemoryNoteRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return ErrNotFound
	}
	delete(r.notes, id)
	return nil
}
