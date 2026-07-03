package controllers

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/service"
	"bookings-api/pkg/middleware"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type CourtController struct {
	service domain.CourtService
}

func NewCourtController() *CourtController {
	return &CourtController{
		service: service.NewCourtService(),
	}
}

// CreateCourt POST /api/courts
func (c *CourtController) CreateCourt(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateCourtRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}

	isAdmin := authUser.Role == "admin"
	court, err := c.service.CreateCourt(&req, authUser.ID, isAdmin)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, court)
}

// GetCourt GET /api/courts/{id}
func (c *CourtController) GetCourt(w http.ResponseWriter, r *http.Request) {
	id, err := parseCourtID(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de cancha inválido")
		return
	}

	court, err := c.service.GetCourtByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, court)
}

// UpdateCourt PUT /api/courts/{id}
func (c *CourtController) UpdateCourt(w http.ResponseWriter, r *http.Request) {
	id, err := parseCourtID(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de cancha inválido")
		return
	}

	var req domain.UpdateCourtRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}

	isAdmin := authUser.Role == "admin"
	court, err := c.service.UpdateCourt(id, &req, authUser.ID, isAdmin)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, court)
}

// DeleteCourt DELETE /api/courts/{id}
func (c *CourtController) DeleteCourt(w http.ResponseWriter, r *http.Request) {
	id, err := parseCourtID(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de cancha inválido")
		return
	}

	authUser, ok := middleware.GetAuthUser(r.Context())
	if !ok || authUser == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}

	isAdmin := authUser.Role == "admin"
	if err := c.service.DeleteCourt(id, authUser.ID, isAdmin); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Cancha eliminada exitosamente"})
}

// GetAllCourts GET /api/courts
func (c *CourtController) GetAllCourts(w http.ResponseWriter, r *http.Request) {
	courts, err := c.service.GetAllCourts()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, courts)
}

// GetOccupiedSlots GET /api/courts/{id}/occupied-slots (público, para cálculo de disponibilidad)
func (c *CourtController) GetOccupiedSlots(w http.ResponseWriter, r *http.Request) {
	id, err := parseCourtID(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de cancha inválido")
		return
	}

	slots, err := c.service.GetOccupiedSlots(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{"slots": slots})
}

func parseCourtID(raw string) (int, error) {
	return strconv.Atoi(raw)
}
