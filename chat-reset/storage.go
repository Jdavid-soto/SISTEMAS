package main

import (
	"sync"
	"time"
)

// ChatStorage maneja el almacenamiento en memoria del chat
type ChatStorage struct {
	users     []User
	messages  []Message
	mu        sync.RWMutex // Mutex para acceso concurrente seguro
	userID    int
	messageID int
}

// NewChatStorage crea una nueva instancia de almacenamiento
func NewChatStorage() *ChatStorage {
	return &ChatStorage{
		users:    make([]User, 0),
		messages: make([]Message, 0),
	}
}

// AddUser registra un nuevo usuario
func (s *ChatStorage) AddUser(name string) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.userID++
	user := User{
		ID:   s.userID,
		Name: name,
	}
	s.users = append(s.users, user)
	return user
}

// GetUsers devuelve todos los usuarios
func (s *ChatStorage) GetUsers() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Retornamos una copia para evitar modificaciones externas
	usersCopy := make([]User, len(s.users))
	copy(usersCopy, s.users)
	return usersCopy
}

// AddMessage guarda un nuevo mensaje
func (s *ChatStorage) AddMessage(user, text string) Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.messageID++
	message := Message{
		ID:        s.messageID,
		User:      user,
		Text:      text,
		Timestamp: time.Now(),
	}
	s.messages = append(s.messages, message)
	return message
}

// GetMessages devuelve todos los mensajes
func (s *ChatStorage) GetMessages() []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Retornamos una copia
	messagesCopy := make([]Message, len(s.messages))
	copy(messagesCopy, s.messages)
	return messagesCopy
}
