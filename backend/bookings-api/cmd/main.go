package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"bookings-api/internal/controllers"
	"bookings-api/pkg/db"

	"github.com/gorilla/mux"
)

func main() {
	// Inicializar conexión a MongoDB
	if err := db.InitDB(); err != nil {
		log.Fatalf("Error inicializando la base de datos: %v", err)
	}
	defer db.CloseDB()

	courtController := controllers.NewCourtController()

	router := mux.NewRouter()
	apiRouter := router.PathPrefix("/api").Subrouter()

	apiRouter.HandleFunc("/courts", courtController.CreateCourt).Methods("POST")
	apiRouter.HandleFunc("/courts", courtController.GetAllCourts).Methods("GET")
	apiRouter.HandleFunc("/courts/{id}", courtController.GetCourt).Methods("GET")
	apiRouter.HandleFunc("/courts/{id}", courtController.UpdateCourt).Methods("PUT")
	apiRouter.HandleFunc("/courts/{id}", courtController.DeleteCourt).Methods("DELETE")

	router.HandleFunc("/health", healthCheck).Methods("GET")

	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	log.Printf("Servidor iniciado en el puerto %s", port)
	log.Printf("Endpoints disponibles:")
	log.Printf("  POST   /api/courts - Crear cancha")
	log.Printf("  GET    /api/courts - Listar todas las canchas")
	log.Printf("  GET    /api/courts/{id} - Obtener cancha por ID")
	log.Printf("  PUT    /api/courts/{id} - Actualizar cancha")
	log.Printf("  DELETE /api/courts/{id} - Eliminar cancha")
	log.Printf("  GET    /health - Health check")

	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), router); err != nil {
		log.Fatalf("Error iniciando el servidor: %v", err)
	}
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "bookings-api"})
}