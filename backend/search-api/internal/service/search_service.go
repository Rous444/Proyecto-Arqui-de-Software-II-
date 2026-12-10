package service

import (
	"errors"
	"fmt"
	"math"
	"os"
	"search-api/internal/domain"
	"search-api/pkg/cache"
	"strings"
	"time"
)

type searchService struct {
	repo  domain.CourtRepository
	cache *cache.CacheManager
}

// NewSearchService crea una nueva instancia del servicio de búsqueda
func NewSearchService(repo domain.CourtRepository, cacheManager *cache.CacheManager) domain.SearchService {
	return &searchService{
		repo:  repo,
		cache: cacheManager,
	}
}

// SearchCourts busca canchas según los criterios proporcionados
func (s *searchService) SearchCourts(req *domain.SearchRequest) (*domain.SearchResponse, error) {
	// Validar y establecer valores por defecto
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100 // Máximo 100 resultados por página
	}

	// Validar tipo de deporte si se proporciona
	if req.SportType != "" {
		if !isValidSportType(req.SportType) {
			return nil, fmt.Errorf("tipo de deporte inválido. Los tipos válidos son: %s", allowedSportTypes())
		}
	}

	// Validar rango de precios
	if req.MinPrice != nil && req.MaxPrice != nil {
		if *req.MinPrice > *req.MaxPrice {
			return nil, errors.New("el precio mínimo no puede ser mayor al precio máximo")
		}
		if *req.MinPrice < 0 || *req.MaxPrice < 0 {
			return nil, errors.New("los precios no pueden ser negativos")
		}
	}

	// Validar ordenamiento
	if err := s.validateSort(req.Sort); err != nil {
		return nil, err
	}

	// Generar clave de caché
	cacheKey := s.cache.GenerateKey("search", map[string]interface{}{
		"sport_type":   req.SportType,
		"location":     req.Location,
		"min_price":    req.MinPrice,
		"max_price":    req.MaxPrice,
		"is_available": req.IsAvailable,
		"search_query": req.SearchQuery,
		"page":         req.Page,
		"limit":        req.Limit,
		"sort":         req.Sort,
	})

	// Intentar obtener de caché
	var response domain.SearchResponse
	if err := s.cache.GetJSON(cacheKey, &response); err == nil {
		return &response, nil
	}

	// Buscar canchas en SolR: la página y el total vienen en una sola consulta
	courts, total, err := s.repo.Search(req)
	if err != nil {
		return nil, err
	}

	// Calcular total de páginas
	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))

	response = domain.SearchResponse{
		Courts:     courts,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}

	// Almacenar en caché (TTL de 5 minutos para búsquedas frecuentes)
	s.cache.SetJSON(cacheKey, response, 5*time.Minute)

	return &response, nil
}

// validateSort valida el formato de ordenamiento
func (s *searchService) validateSort(sort []string) error {
	validFields := map[string]bool{
		"name":           true,
		"price_per_hour": true,
		"created_at":     true,
		"updated_at":     true,
		"location":       true,
		"sport_type":     true,
	}

	for i, sortField := range sort {
		// Formato esperado: "field_name asc" o "field_name desc"
		parts := strings.Fields(sortField)
		if len(parts) != 2 {
			return errors.New("formato de ordenamiento inválido. Use: 'campo asc' o 'campo desc'")
		}

		field := parts[0]
		direction := strings.ToLower(parts[1])
		sort[i] = field + " " + direction

		if !validFields[field] {
			return fmt.Errorf("campo de ordenamiento inválido: %s. Campos válidos: name, price_per_hour, created_at, updated_at, location, sport_type", field)
		}

		if direction != "asc" && direction != "desc" {
			return errors.New("dirección de ordenamiento inválida. Use 'asc' o 'desc'")
		}
	}

	return nil
}

// GetCourtByID obtiene una cancha por su ID
func (s *searchService) GetCourtByID(id int) (*domain.Court, error) {
	if id <= 0 {
		return nil, errors.New("ID de cancha inválido")
	}

	cacheKey := fmt.Sprintf("court:%d", id)

	// Intentar obtener de caché
	var court domain.Court
	if err := s.cache.GetJSON(cacheKey, &court); err == nil {
		return &court, nil
	}

	courtPtr, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if courtPtr == nil {
		return nil, errors.New("cancha no encontrada")
	}

	// Almacenar en caché
	s.cache.SetJSON(cacheKey, *courtPtr, 10*time.Minute)

	return courtPtr, nil
}

// GetCourtsBySportType obtiene canchas por tipo de deporte
func (s *searchService) GetCourtsBySportType(sportType string) ([]*domain.Court, error) {
	// Validar tipo de deporte
	if !isValidSportType(sportType) {
		return nil, fmt.Errorf("tipo de deporte inválido. Los tipos válidos son: %s", allowedSportTypes())
	}

	cacheKey := fmt.Sprintf("sport:%s", sportType)

	// Intentar obtener de caché
	var courts []*domain.Court
	if err := s.cache.GetJSON(cacheKey, &courts); err == nil {
		return courts, nil
	}

	courts, err := s.repo.GetBySportType(sportType)
	if err != nil {
		return nil, err
	}

	// Almacenar en caché
	s.cache.SetJSON(cacheKey, courts, 5*time.Minute)

	return courts, nil
}

func allowedSportTypes() string {
	types := os.Getenv("SPORT_TYPES")
	if types == "" {
		types = "football,tennis,padel"
	}
	return types
}

func isValidSportType(sport string) bool {
	for _, t := range strings.Split(allowedSportTypes(), ",") {
		if strings.TrimSpace(t) == sport {
			return true
		}
	}
	return false
}
