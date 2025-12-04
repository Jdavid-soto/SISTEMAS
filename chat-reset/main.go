package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Crear el almacenamiento
	storage := NewChatStorage()

	// Crear el handler
	handler := NewChatHandler(storage)

	// Registrar las rutas
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetUsers(w, r)
		case http.MethodPost:
			handler.CreateUser(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/messages", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetMessages(w, r)
		case http.MethodPost:
			handler.CreateMessage(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	})

	// Ruta de bienvenida
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, "Servidor de Chat REST activo\n")
		fmt.Fprintf(w, "\nEndpoints disponibles:\n")
		fmt.Fprintf(w, "  POST /users       - Crear usuario\n")
		fmt.Fprintf(w, "  GET  /users       - Listar usuarios\n")
		fmt.Fprintf(w, "  POST /messages    - Enviar mensaje\n")
		fmt.Fprintf(w, "  GET  /messages    - Obtener mensajes\n")
	})

	// Iniciar el servidor
	port := ":8080"
	log.Printf("Servidor iniciado en http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
