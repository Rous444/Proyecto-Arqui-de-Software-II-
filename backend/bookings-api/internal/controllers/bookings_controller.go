package controllers

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/service"
	"bookings-api/pkg/middleware"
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

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}

	// Forzamos el usuario desde el token para evitar suplantación
	req.UserID = authUser.ID

	booking, err := c.service.CreateBooking(&req, authUser.ID)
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

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}

	userID := authUser.ID
	isAdmin := authUser.Role == "admin"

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
		StartTime *time.Time `json:"start_time,omitempty"`
		EndTime   *time.Time `json:"end_time,omitempty"`
	}
	var b body
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}

	booking, err := c.service.RequestChange(id, authUser.ID, b.StartTime, b.EndTime)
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

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}
	if authUser.Role != "admin" {
		respondWithError(w, http.StatusForbidden, "Acceso denegado. Se requieren permisos de administrador")
		return
	}

	booking, err := c.service.AdminAction(id, authUser.ID, req.Action)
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

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}
	userID := authUser.ID
	isAdmin := authUser.Role == "admin"

	err := c.service.DeleteBooking(id, userID, isAdmin)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Reserva eliminada exitosamente"})
}

// GetAllBookings maneja la obtención de reservas
// GET /api/bookings?user_id=X&court_id=Y
func (c *BookingController) GetAllBookings(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}
	isAdmin := authUser.Role == "admin"

	courtIDParam := r.URL.Query().Get("court_id")
	if courtIDParam != "" {
		bookings, err := c.service.GetCourtBookings(courtIDParam)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondWithJSON(w, http.StatusOK, bookings)
		return
	}

	userIDParam := r.URL.Query().Get("user_id")

	if userIDParam != "" {
		userID, err := strconv.Atoi(userIDParam)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "user_id inválido")
			return
		}
		if !isAdmin && userID != authUser.ID {
			respondWithError(w, http.StatusForbidden, "no puedes consultar reservas de otro usuario")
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

	if !isAdmin {
		respondWithError(w, http.StatusForbidden, "se requieren permisos de administrador para listar todas las reservas")
		return
	}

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
