package domain

import "time"

// Booking representa una reserva en el sistema
type Booking struct {
	ID           string    `json:"id" bson:"_id,omitempty"`
	CourtID      string    `json:"court_id" bson:"court_id"`
	UserID       int       `json:"user_id" bson:"user_id"`
	StartTime    time.Time `json:"start_time" bson:"start_time"`
	EndTime      time.Time `json:"end_time" bson:"end_time"`
	Date         time.Time `json:"date" bson:"date"`
	TotalPrice   float64   `json:"total_price" bson:"total_price"`
	Status       string    `json:"status" bson:"status"` // "pending", "confirmed", "cancelled"
	OwnerID      int       `json:"owner_id" bson:"owner_id"` // ID del dueño de la cancha
	CreatedAt    time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" bson:"updated_at"`
}

// CreateBookingRequest representa la solicitud para crear una reserva
type CreateBookingRequest struct {
	CourtID   string    `json:"court_id"`
	UserID    int       `json:"user_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Date      time.Time `json:"date"`
	OwnerID   int       `json:"owner_id"`
}

// UpdateBookingRequest representa la solicitud para actualizar una reserva
type UpdateBookingRequest struct {
	Status     *string    `json:"status,omitempty"`
	StartTime  *time.Time `json:"start_time,omitempty"`
	EndTime    *time.Time `json:"end_time,omitempty"`
	TotalPrice *float64   `json:"total_price,omitempty"`
}

// BookingRepository define la interfaz para el repositorio de reservas
type BookingRepository interface {
	Create(booking *Booking) error
	GetByID(id string) (*Booking, error)
	Update(id string, booking *Booking) error
	Delete(id string) error
	GetAll() ([]*Booking, error)
}

// BookingService define la interfaz para el servicio de reservas
type BookingService interface {
	CreateBooking(req *CreateBookingRequest, userID int) (*Booking, error)
	GetBookingByID(id string) (*Booking, error)
	UpdateBooking(id string, req *UpdateBookingRequest, userID int, isAdmin bool) (*Booking, error)
	DeleteBooking(id string, userID int, isAdmin bool) error
	GetAllBookings() ([]*Booking, error)
}

