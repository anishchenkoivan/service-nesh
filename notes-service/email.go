package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
)

type EmailEvent string

const (
	EventCreated EmailEvent = "created"
	EventUpdated EmailEvent = "updated"
	EventSend    EmailEvent = "send"
)

type EmailRequest struct {
	Event EmailEvent `json:"event"`
	Note  Note       `json:"note"`
	To    string     `json:"to"`
}

type EmailClient struct {
	url    string
	client *http.Client
}

func NewEmailClient(url string) *EmailClient {
	return &EmailClient{url: url, client: &http.Client{}}
}

func (c *EmailClient) Notify(event EmailEvent, note Note) {
	body, err := json.Marshal(EmailRequest{Event: event, Note: note})
	if err != nil {
		log.Printf("email: marshal request: %v", err)
		return
	}
	resp, err := c.client.Post(c.url+"/emails", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("email: notify %q failed: %v", event, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("email: notify %q returned status %d", event, resp.StatusCode)
	}
}
