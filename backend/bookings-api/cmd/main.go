package main

import (
	"bookings-api/internal/controllers"
	"bookings-api/pkg/db"
	"bookings-api/pkg/middleware"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	// Inicializar conexión a MongoDB
	if err := db.InitDB(); err != nil {
		log.Fatalf("Error inicializando la base de datos: %v", err)
	}
	defer db.CloseDB()

	bookingController := controllers.NewBookingController()

	router := mux.NewRouter()

	// Aplicar CORS a todas las rutas
	router.Use(middleware.CORSMiddleware)

	apiRouter := router.PathPrefix("/api").Subrouter()

	apiRouter.HandleFunc("/bookings", bookingController.CreateBooking).Methods("POST", "OPTIONS")
	apiRouter.HandleFunc("/bookings", bookingController.GetAllBookings).Methods("GET", "OPTIONS")
	apiRouter.HandleFunc("/bookings/{id}", bookingController.GetBooking).Methods("GET", "OPTIONS")
	apiRouter.HandleFunc("/bookings/{id}", bookingController.UpdateBooking).Methods("PUT", "OPTIONS")
	apiRouter.HandleFunc("/bookings/{id}", bookingController.DeleteBooking).Methods("DELETE", "OPTIONS")

	// Nuevas rutas para flujo de aprobación
	apiRouter.HandleFunc("/bookings/{id}/action/request-change", bookingController.RequestChange).Methods("POST", "OPTIONS")
	apiRouter.HandleFunc("/bookings/{id}/action/admin", bookingController.AdminAction).Methods("POST", "OPTIONS")

	router.HandleFunc("/health", healthCheck).Methods("GET")

	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	log.Printf("Servidor iniciado en el puerto %s", port)
	log.Printf("Endpoints disponibles:")
	log.Printf("  POST   /api/bookings - Crear reserva")
	log.Printf("  GET    /api/bookings - Listar todas las reservas")
	log.Printf("  GET    /api/bookings/{id} - Obtener reserva por ID")
	log.Printf("  PUT    /api/bookings/{id} - Actualizar reserva")
	log.Printf("  DELETE /api/bookings/{id} - Eliminar reserva")
	log.Printf("  POST   /api/bookings/{id}/action/request-change - Solicitar cambio (usuario)")
	log.Printf("  POST   /api/bookings/{id}/action/admin - Aprobar/Rechazar cambio (admin)")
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
