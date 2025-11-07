package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"users-api/internal/controllers"
	"users-api/internal/domain"
	"users-api/pkg/db"
	"users-api/pkg/middleware"

	"github.com/gorilla/mux"
)

func main() {
	// Inicializar conexión a la base de datos con GORM
	if err := db.InitDB(); err != nil {
		log.Fatalf("Error inicializando la base de datos: %v", err)
	}
	defer db.CloseDB()

	// Migrar esquema de base de datos (crear/actualizar tablas)
	if err := db.DB.AutoMigrate(&domain.User{}); err != nil {
		log.Fatalf("Error migrando la base de datos: %v", err)
	}

	// Inicializar controlador
	userController := controllers.NewUserController()

	// Configurar rutas
	router := mux.NewRouter()

	// Aplicar CORS a todas las rutas
	router.Use(middleware.CORSMiddleware)

	apiRouter := router.PathPrefix("/api").Subrouter()

	// Rutas públicas (sin autenticación)
	apiRouter.HandleFunc("/users/login", userController.Login).Methods("POST", "OPTIONS")
	apiRouter.HandleFunc("/users", userController.CreateUser).Methods("POST", "OPTIONS")                // Registro público
	apiRouter.HandleFunc("/users/{id}/validate", userController.ValidateUser).Methods("GET", "OPTIONS") // Validación para microservicios

	// Rutas protegidas que requieren solo autenticación
	protectedRouter := apiRouter.PathPrefix("").Subrouter()
	protectedRouter.Use(middleware.AuthMiddleware)
	protectedRouter.HandleFunc("/users/me", userController.GetMe).Methods("GET", "OPTIONS")
	protectedRouter.HandleFunc("/users/{id}", userController.GetUser).Methods("GET", "OPTIONS")

	// Rutas que requieren ser admin o dueño del recurso
	adminOrOwnerRouter := apiRouter.PathPrefix("").Subrouter()
	adminOrOwnerRouter.Use(middleware.AuthMiddleware)
	adminOrOwnerRouter.Use(middleware.AdminOrOwnerMiddleware)
	adminOrOwnerRouter.HandleFunc("/users/{id}", userController.UpdateUser).Methods("PUT", "OPTIONS")
	adminOrOwnerRouter.HandleFunc("/users/{id}", userController.DeleteUser).Methods("DELETE", "OPTIONS")

	// Rutas que requieren ser admin
	adminRouter := apiRouter.PathPrefix("").Subrouter()
	adminRouter.Use(middleware.AuthMiddleware)
	adminRouter.Use(middleware.AdminOnlyMiddleware)
	adminRouter.HandleFunc("/users", userController.ListUsers).Methods("GET", "OPTIONS")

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
	log.Printf("  GET    /api/users/me - Obtener usuario actual")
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
