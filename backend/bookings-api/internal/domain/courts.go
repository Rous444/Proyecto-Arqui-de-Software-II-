package domain

import "time"

// Court representa una cancha deportiva (entidad principal)
type Court struct {
	ID           int       `json:"id" bson:"id"`
	Name         string    `json:"name" bson:"name"`
	SportType    string    `json:"sport_type" bson:"sport_type"`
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

// CreateCourtRequest solicitud para crear una cancha
type CreateCourtRequest struct {
	Name         string  `json:"name"`
	SportType    string  `json:"sport_type"`
	Location     string  `json:"location"`
	Address      string  `json:"address"`
	PricePerHour float64 `json:"price_per_hour"`
	Description  string  `json:"description"`
	ImageURL     string  `json:"image_url"`
	IsAvailable  bool    `json:"is_available"`
	OwnerID      int     `json:"owner_id"`
}

// UpdateCourtRequest solicitud para actualizar una cancha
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

// CourtRepository interfaz del repositorio de canchas
type CourtRepository interface {
	Create(court *Court) error
	GetByID(id int) (*Court, error)
	Update(id int, court *Court) error
	Delete(id int) error
	GetAll() ([]*Court, error)
	Count() (int64, error)
}

// CourtService interfaz del servicio de canchas
type CourtService interface {
	CreateCourt(req *CreateCourtRequest, userID int, isAdmin bool) (*Court, error)
	GetCourtByID(id int) (*Court, error)
	UpdateCourt(id int, req *UpdateCourtRequest, userID int, isAdmin bool) (*Court, error)
	DeleteCourt(id int, userID int, isAdmin bool) error
	GetAllCourts() ([]*Court, error)
	GetOccupiedSlots(courtID int) ([]OccupiedSlot, error)
}

// OccupiedSlot representa un horario ocupado de una cancha
type OccupiedSlot struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}
