package main

import "time"

// User representa un usuario conectado al chat
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Message representa un mensaje en el chat
type Message struct {
	ID        int       `json:"id"`
	User      string    `json:"user"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}

// CreateUserRequest es el payload para crear un usuario
type CreateUserRequest struct {
	Name string `json:"name"`
}

// CreateMessageRequest es el payload para enviar un mensaje
type CreateMessageRequest struct {
	User string `json:"user"`
	Text string `json:"text"`
}
