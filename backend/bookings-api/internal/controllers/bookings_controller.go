package controllers

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type BookingController struct {
	service domain.BookingService
}

// NewBookingController crea una nueva instancia del controlador de reservas
func NewBookingController() *BookingController {
	return &BookingController{
		service: service.NewBookingService(),
	}
}

// CreateBooking maneja la creación de una nueva reserva
// POST /api/bookings
func (c *BookingController) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateBookingRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	// Obtener userID del token JWT (por ahora usar el UserID del request)
	// En producción, esto vendría del middleware de autenticación
	userID := req.UserID

	booking, err := c.service.CreateBooking(&req, userID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, booking)
}

// GetBooking maneja la obtención de una reserva por ID
// GET /api/bookings/{id}
func (c *BookingController) GetBooking(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "ID de reserva inválido")
		return
	}

	booking, err := c.service.GetBookingByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, booking)
}

// UpdateBooking maneja la actualización de una reserva
// PUT /api/bookings/{id}
func (c *BookingController) UpdateBooking(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "ID de reserva inválido")
		return
	}

	var req domain.UpdateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	// Obtener userID y isAdmin del token JWT (por ahora usar valores por defecto)
	// En producción, esto vendría del middleware de autenticación
	userID := 0      // Se obtendría del token
	isAdmin := false // Se obtendría del token

	booking, err := c.service.UpdateBooking(id, &req, userID, isAdmin)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, booking)
}

// RequestChange maneja la solicitud de modificación de una reserva (usuario)
// POST /api/bookings/{id}/action/request-change
func (c *BookingController) RequestChange(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "ID de reserva inválido")
		return
	}
	type body struct {
		UserID    int        `json:"user_id"`
		StartTime *time.Time `json:"start_time,omitempty"`
		EndTime   *time.Time `json:"end_time,omitempty"`
	}
	var b body
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}
	booking, err := c.service.RequestChange(id, b.UserID, b.StartTime, b.EndTime)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, booking)
}

// AdminAction maneja approve/reject de una solicitud pendiente
// POST /api/bookings/{id}/action/admin
func (c *BookingController) AdminAction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "ID de reserva inválido")
		return
	}
	var req domain.AdminActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}
	adminID := 0 // TODO: obtener de JWT
	booking, err := c.service.AdminAction(id, adminID, req.Action)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, booking)
}

// DeleteBooking maneja la eliminación de una reserva
// DELETE /api/bookings/{id}
func (c *BookingController) DeleteBooking(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "ID de reserva inválido")
		return
	}

	// Obtener userID y isAdmin del token JWT (por ahora usar valores por defecto)
	// En producción, esto vendría del middleware de autenticación
	userID := 0      // Se obtendría del token
	isAdmin := false // Se obtendría del token

	err := c.service.DeleteBooking(id, userID, isAdmin)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Reserva eliminada exitosamente"})
}

// GetAllBookings maneja la obtención de todas las reservas
// GET /api/bookings
func (c *BookingController) GetAllBookings(w http.ResponseWriter, r *http.Request) {
	// Verificar si se solicita filtro por usuario
	userIDParam := r.URL.Query().Get("user_id")

	if userIDParam != "" {
		// Parsear user_id
		userID, err := strconv.Atoi(userIDParam)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "user_id inválido")
			return
		}

		bookings, err := c.service.GetUserBookings(userID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondWithJSON(w, http.StatusOK, bookings)
		return
	}

	// Sin filtro: devolver todas las reservas
	bookings, err := c.service.GetAllBookings()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, bookings)
}

// Helper functions

// respondWithError envía una respuesta de error en formato JSON
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON envía una respuesta en formato JSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
