package controllers

import (
	"encoding/json"
	"net/http"
	"search-api/internal/domain"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

type SearchController struct {
	service domain.SearchService
}

// NewSearchController crea una nueva instancia del controlador de búsqueda
func NewSearchController(service domain.SearchService) *SearchController {
	return &SearchController{
		service: service,
	}
}

// SearchCourts maneja la búsqueda de canchas
// GET /api/search/courts
func (c *SearchController) SearchCourts(w http.ResponseWriter, r *http.Request) {
	// Obtener parámetros de query
	req := &domain.SearchRequest{}

	// Tipo de deporte
	if sportType := r.URL.Query().Get("sport_type"); sportType != "" {
		req.SportType = sportType
	}

	// Ubicación
	if location := r.URL.Query().Get("location"); location != "" {
		req.Location = location
	}

	// Precio mínimo
	if minPriceStr := r.URL.Query().Get("min_price"); minPriceStr != "" {
		if minPrice, err := strconv.ParseFloat(minPriceStr, 64); err == nil {
			req.MinPrice = &minPrice
		}
	}

	// Precio máximo
	if maxPriceStr := r.URL.Query().Get("max_price"); maxPriceStr != "" {
		if maxPrice, err := strconv.ParseFloat(maxPriceStr, 64); err == nil {
			req.MaxPrice = &maxPrice
		}
	}

	// Disponibilidad
	if availableStr := r.URL.Query().Get("is_available"); availableStr != "" {
		if available, err := strconv.ParseBool(availableStr); err == nil {
			req.IsAvailable = &available
		}
	}

	// Búsqueda general
	if searchQuery := r.URL.Query().Get("q"); searchQuery != "" {
		req.SearchQuery = searchQuery
	}

	// Paginación
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			req.Page = page
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			req.Limit = limit
		}
	}

	// Ordenamiento (puede venir como sort=price_per_hour asc,name desc)
	if sortStr := r.URL.Query().Get("sort"); sortStr != "" {
		req.Sort = strings.Split(sortStr, ",")
	}

	// También aceptar POST con body JSON
	if r.Method == "POST" {
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
			return
		}
	}

	response, err := c.service.SearchCourts(req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

// GetCourt maneja la obtención de una cancha por ID
// GET /api/search/courts/{id}
func (c *SearchController) GetCourt(w http.ResponseWriter, r *http.Request) {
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

// GetCourtsBySportType maneja la obtención de canchas por tipo de deporte
// GET /api/search/courts/sport/{sportType}
func (c *SearchController) GetCourtsBySportType(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sportType := vars["sportType"]

	courts, err := c.service.GetCourtsBySportType(sportType)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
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
