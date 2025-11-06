package domain

import "time"

// Court representa una cancha de fútbol en el sistema
type Court struct {
	ID           string    `json:"id" bson:"_id,omitempty"`
	Name         string    `json:"name" bson:"name"`
	SportType    string    `json:"sport_type" bson:"sport_type"` // "football", "tennis", "padel"
	Location     string    `json:"location" bson:"location"`
	Address      string    `json:"address" bson:"address"`
	PricePerHour float64   `json:"price_per_hour" bson:"price_per_hour"`
	Description  string    `json:"description" bson:"description"`
	ImageURL     string    `json:"image_url" bson:"image_url"`
	IsAvailable  bool      `json:"is_available" bson:"is_available"`
	OwnerID      int       `json:"owner_id" bson:"owner_id"`
	CreatedAt    time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" bson:"updated_at"`
}

// CreateCourtRequest representa la solicitud para crear una cancha
type CreateCourtRequest struct {
	Name         string  `json:"name"`
	SportType    string  `json:"sport_type"`
	Location     string  `json:"location"`
	Address      string  `json:"address"`
	PricePerHour float64 `json:"price_per_hour"`
	Description  string  `json:"description"`
	ImageURL     string  `json:"image_url,omitempty"`
	IsAvailable  bool    `json:"is_available"`
	OwnerID      int     `json:"owner_id"`
}

// UpdateCourtRequest representa la solicitud para actualizar una cancha
type UpdateCourtRequest struct {
	Name         *string  `json:"name,omitempty"`
	SportType    *string  `json:"sport_type,omitempty"`
	Location     *string  `json:"location,omitempty"`
	Address      *string  `json:"address,omitempty"`
	PricePerHour *float64 `json:"price_per_hour,omitempty"`
	Description  *string  `json:"description,omitempty"`
	ImageURL     *string  `json:"image_url,omitempty"`
	IsAvailable  *bool    `json:"is_available,omitempty"`
}

// CourtRepository define la interfaz para el repositorio de canchas
type CourtRepository interface {
	Create(court *Court) error
	GetByID(id string) (*Court, error)
	Update(id string, court *Court) error
	Delete(id string) error
	GetAll() ([]*Court, error)
}

// CourtService define la interfaz para el servicio de canchas
type CourtService interface {
	CreateCourt(req *CreateCourtRequest, userID int) (*Court, error)
	GetCourtByID(id string) (*Court, error)
	UpdateCourt(id string, req *UpdateCourtRequest, userID int, isAdmin bool) (*Court, error)
	DeleteCourt(id string, userID int, isAdmin bool) error
	GetAllCourts() ([]*Court, error)
}
