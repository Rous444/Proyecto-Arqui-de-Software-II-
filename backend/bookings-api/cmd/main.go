package main

import (
	"bookings-api/internal/controllers"
	"bookings-api/internal/seed"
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
	if err := db.InitDB(); err != nil {
		log.Fatalf("Error inicializando la base de datos: %v", err)
	}
	defer db.CloseDB()

	if err := seed.SeedCourtsIfEmpty(); err != nil {
		log.Printf("Advertencia: error en seed de canchas: %v", err)
	}

	bookingController := controllers.NewBookingController()
	courtController := controllers.NewCourtController()

	router := mux.NewRouter()
	router.Use(middleware.CORSMiddleware)

	apiRouter := router.PathPrefix("/api").Subrouter()

	// Canchas: GET por ID y slots ocupados públicos (para search-api / RabbitMQ consumer)
	apiRouter.HandleFunc("/courts", courtController.GetAllCourts).Methods("GET", "OPTIONS")
	apiRouter.HandleFunc("/courts/{id}", courtController.GetCourt).Methods("GET", "OPTIONS")
	apiRouter.HandleFunc("/courts/{id}/occupied-slots", courtController.GetOccupiedSlots).Methods("GET", "OPTIONS")

	// Canchas: escritura requiere auth
	courtsProtected := apiRouter.PathPrefix("").Subrouter()
	courtsProtected.Use(middleware.AuthMiddleware)
	courtsProtected.HandleFunc("/courts", courtController.CreateCourt).Methods("POST", "OPTIONS")

	courtsProtected.HandleFunc("/courts/{id}", courtController.UpdateCourt).Methods("PUT", "OPTIONS")
	courtsProtected.HandleFunc("/courts/{id}", courtController.DeleteCourt).Methods("DELETE", "OPTIONS")

	// Reservas: todas requieren auth
	protectedRouter := apiRouter.PathPrefix("").Subrouter()
	protectedRouter.Use(middleware.AuthMiddleware)
	protectedRouter.HandleFunc("/bookings", bookingController.CreateBooking).Methods("POST", "OPTIONS")
	protectedRouter.HandleFunc("/bookings", bookingController.GetAllBookings).Methods("GET", "OPTIONS")
	protectedRouter.HandleFunc("/bookings/{id}", bookingController.GetBooking).Methods("GET", "OPTIONS")
	protectedRouter.HandleFunc("/bookings/{id}", bookingController.UpdateBooking).Methods("PUT", "OPTIONS")
	protectedRouter.HandleFunc("/bookings/{id}", bookingController.DeleteBooking).Methods("DELETE", "OPTIONS")
	protectedRouter.HandleFunc("/bookings/{id}/action/request-change", bookingController.RequestChange).Methods("POST", "OPTIONS")

	adminRouter := apiRouter.PathPrefix("").Subrouter()
	adminRouter.Use(middleware.AuthMiddleware)
	adminRouter.Use(middleware.AdminOnlyMiddleware)
	adminRouter.HandleFunc("/bookings/{id}/action/admin", bookingController.AdminAction).Methods("POST", "OPTIONS")

	router.HandleFunc("/health", healthCheck).Methods("GET")

	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	log.Printf("Servidor iniciado en el puerto %s", port)
	log.Printf("Endpoints disponibles:")
	log.Printf("  GET      /api/courts/{id} - Obtener cancha (público)")
	log.Printf("  POST     /api/courts - Crear cancha (auth)")
	log.Printf("  GET      /api/courts - Listar canchas (público)")
	log.Printf("  PUT      /api/courts/{id} - Actualizar cancha (auth)")
	log.Printf("  DELETE   /api/courts/{id} - Eliminar cancha (auth)")
	log.Printf("  POST     /api/bookings - Crear reserva")
	log.Printf("  GET      /api/bookings - Listar reservas")
	log.Printf("  GET      /health - Health check")

	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), router); err != nil {
		log.Fatalf("Error iniciando el servidor: %v", err)
	}
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "bookings-api"})
}
