package main

import "log"

type Note struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type EmailRequest struct {
	Event string `json:"event"` // created | updated | send
	Note  Note   `json:"note"`
	To    string `json:"to"`
}

type Sender struct {
	defaultTo string
}

func NewSender() *Sender {
	return &Sender{defaultTo: "example@email.com"}
}

func (s *Sender) Send(req EmailRequest) {
	to := req.To
	if to == "" {
		to = s.defaultTo
	}
	log.Printf("Delivering [id=%s, title=%q, content=%q, event=%s] to %s",
		req.Note.ID, req.Note.Title, req.Note.Content, req.Event, to)
}
