package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// ChatHandler maneja todas las rutas del chat
type ChatHandler struct {
	storage *ChatStorage
}

// NewChatHandler crea un nuevo handler
func NewChatHandler(storage *ChatStorage) *ChatHandler {
	return &ChatHandler{storage: storage}
}

// CreateUser maneja POST /users
func (h *ChatHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Solo aceptar POST
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Decodificar el JSON del body
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Validar que el nombre no esté vacío
	if req.Name == "" {
		http.Error(w, "El nombre es requerido", http.StatusBadRequest)
		return
	}

	// Crear el usuario
	user := h.storage.AddUser(req.Name)

	// Responder con el usuario creado
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201
	json.NewEncoder(w).Encode(user)

	log.Printf("Usuario creado: %s (ID: %d)", user.Name, user.ID)
}

// GetUsers maneja GET /users
func (h *ChatHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	// Solo aceptar GET
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Obtener usuarios
	users := h.storage.GetUsers()

	// Responder con la lista de usuarios
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// CreateMessage maneja POST /messages
func (h *ChatHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	// Solo aceptar POST
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Decodificar el JSON del body
	var req CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Validar campos requeridos
	if req.User == "" || req.Text == "" {
		http.Error(w, "Usuario y texto son requeridos", http.StatusBadRequest)
		return
	}

	// Crear el mensaje
	message := h.storage.AddMessage(req.User, req.Text)

	// Responder con el mensaje creado
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201
	json.NewEncoder(w).Encode(message)

	log.Printf("Mensaje de %s: %s", message.User, message.Text)
}

// GetMessages maneja GET /messages
func (h *ChatHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	// Solo aceptar GET
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Obtener mensajes
	messages := h.storage.GetMessages()

	// Responder con la lista de mensajes
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}
