package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"users-api/internal/controllers"
	"users-api/pkg/db"

	"github.com/gorilla/mux"
)

func main() {
	// Inicializar conexión a la base de datos
	if err := db.InitDB(); err != nil {
		log.Fatalf("Error inicializando la base de datos: %v", err)
	}
	defer db.CloseDB()

	// Crear tabla de usuarios si no existe
	if err := createUsersTable(); err != nil {
		log.Fatalf("Error creando la tabla de usuarios: %v", err)
	}

	// Inicializar controlador
	userController := controllers.NewUserController()

	// Configurar rutas
	router := mux.NewRouter()
	apiRouter := router.PathPrefix("/api").Subrouter()

	// Rutas de usuarios
	apiRouter.HandleFunc("/users", userController.CreateUser).Methods("POST")
	apiRouter.HandleFunc("/users", userController.ListUsers).Methods("GET")
	apiRouter.HandleFunc("/users/{id}", userController.GetUser).Methods("GET")
	apiRouter.HandleFunc("/users/{id}", userController.UpdateUser).Methods("PUT")
	apiRouter.HandleFunc("/users/{id}", userController.DeleteUser).Methods("DELETE")
	apiRouter.HandleFunc("/users/login", userController.Login).Methods("POST")

	// Ruta de salud
	router.HandleFunc("/health", healthCheck).Methods("GET")

	// Obtener puerto de variable de entorno o usar 3001 por defecto
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	log.Printf("Servidor iniciado en el puerto %s", port)
	log.Printf("Endpoints disponibles:")
	log.Printf("  POST   /api/users - Crear usuario")
	log.Printf("  GET    /api/users - Listar usuarios")
	log.Printf("  GET    /api/users/{id} - Obtener usuario")
	log.Printf("  PUT    /api/users/{id} - Actualizar usuario")
	log.Printf("  DELETE /api/users/{id} - Eliminar usuario")
	log.Printf("  POST   /api/users/login - Login")
	log.Printf("  GET    /health - Health check")

	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), router); err != nil {
		log.Fatalf("Error iniciando el servidor: %v", err)
	}
}

// healthCheck maneja el endpoint de health check
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "users-api"})
}

// createUsersTable crea la tabla de usuarios si no existe
func createUsersTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			password VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			last_name VARCHAR(255) NOT NULL,
			role VARCHAR(50) NOT NULL DEFAULT 'user',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			INDEX idx_users_email (email)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	_, err := db.DB.Exec(query)
	return err
}
