package domain

import "time"

// Court representa una cancha deportiva en el sistema
type Court struct {
	ID           int       `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	SportType    string    `json:"sport_type" db:"sport_type"` // "football", "tennis", "padel"
	Location     string    `json:"location" db:"location"`
	Address      string    `json:"address" db:"address"`
	PricePerHour float64   `json:"price_per_hour" db:"price_per_hour"`
	Description  string    `json:"description" db:"description"`
	ImageURL     string    `json:"image_url" db:"image_url"`
	IsAvailable  bool      `json:"is_available" db:"is_available"`
	OwnerID      int       `json:"owner_id" db:"owner_id"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// SearchRequest representa los parámetros de búsqueda
type SearchRequest struct {
	SportType   string   `json:"sport_type,omitempty"`   // "football", "tennis", "padel"
	Location    string   `json:"location,omitempty"`     // Ubicación o ciudad
	MinPrice    *float64 `json:"min_price,omitempty"`    // Precio mínimo por hora
	MaxPrice    *float64 `json:"max_price,omitempty"`    // Precio máximo por hora
	IsAvailable *bool    `json:"is_available,omitempty"` // Solo canchas disponibles
	SearchQuery string   `json:"search_query,omitempty"` // Búsqueda general (nombre, descripción)
	Page        int      `json:"page,omitempty"`         // Página para paginación
	Limit       int      `json:"limit,omitempty"`        // Límite de resultados
	Sort        []string `json:"sort,omitempty"`         // Ordenamiento: ["price_per_hour asc", "name desc"]
}

// SearchResponse representa la respuesta de búsqueda con paginación
type SearchResponse struct {
	Courts     []*Court `json:"courts"`
	Total      int      `json:"total"`
	Page       int      `json:"page"`
	Limit      int      `json:"limit"`
	TotalPages int      `json:"total_pages"`
}

// CourtRepository define la interfaz para el repositorio de canchas.
// Search devuelve la página pedida y el total de resultados.
type CourtRepository interface {
	Search(filters *SearchRequest) ([]*Court, int, error)
	GetByID(id int) (*Court, error)
	GetBySportType(sportType string) ([]*Court, error)
	GetByLocation(location string) ([]*Court, error)
}

// SearchService define la interfaz para el servicio de búsqueda
type SearchService interface {
	SearchCourts(req *SearchRequest) (*SearchResponse, error)
	GetCourtByID(id int) (*Court, error)
	GetCourtsBySportType(sportType string) ([]*Court, error)
}
