package controllers

import (
	"encoding/json"
	"net/http"
	"products-api/internal/domain"
	"products-api/internal/service"
	"strconv"

	"github.com/gorilla/mux"
)

type CourtController struct {
	service domain.CourtService
}

// NewCourtController crea una nueva instancia del controlador de canchas
func NewCourtController() *CourtController {
	return &CourtController{
		service: service.NewCourtService(),
	}
}

// CreateCourt maneja la creación de una nueva cancha
// POST /api/courts
func (c *CourtController) CreateCourt(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateCourtRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	// Obtener userID del token JWT (por ahora usar el OwnerID del request)
	// En producción, esto vendría del middleware de autenticación
	userID := req.OwnerID

	court, err := c.service.CreateCourt(&req, userID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, court)
}

// GetCourt maneja la obtención de una cancha por ID
// GET /api/courts/{id}
func (c *CourtController) GetCourt(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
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

// UpdateCourt maneja la actualización de una cancha
// PUT /api/courts/{id}
func (c *CourtController) UpdateCourt(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de cancha inválido")
		return
	}

	var req domain.UpdateCourtRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	// Obtener userID y isAdmin del token JWT (por ahora usar valores por defecto)
	// En producción, esto vendría del middleware de autenticación
	userID := 0      // Se obtendría del token
	isAdmin := false // Se obtendría del token

	court, err := c.service.UpdateCourt(id, &req, userID, isAdmin)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, court)
}

// DeleteCourt maneja la eliminación de una cancha
// DELETE /api/courts/{id}
func (c *CourtController) DeleteCourt(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de cancha inválido")
		return
	}

	// Obtener userID y isAdmin del token JWT (por ahora usar valores por defecto)
	// En producción, esto vendría del middleware de autenticación
	userID := 0      // Se obtendría del token
	isAdmin := false // Se obtendría del token

	err = c.service.DeleteCourt(id, userID, isAdmin)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Cancha eliminada exitosamente"})
}

// GetAllCourts maneja la obtención de todas las canchas
// GET /api/courts
func (c *CourtController) GetAllCourts(w http.ResponseWriter, r *http.Request) {
	courts, err := c.service.GetAllCourts()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, courts)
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
