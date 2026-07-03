package domain

import "time"

// CourtSummary datos de la cancha incluidos en respuestas de reserva
type CourtSummary struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Location    string `json:"location"`
	Description string `json:"description"`
	SportType   string `json:"sport_type"`
}

// UserSummary datos mínimos del usuario incluidos en respuestas de reserva
type UserSummary struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Booking representa una reserva en el sistema
type Booking struct {
	ID         string    `json:"id" bson:"_id,omitempty"`
	CourtID    string    `json:"court_id" bson:"court_id"`
	UserID     int       `json:"user_id" bson:"user_id"`
	StartTime  time.Time `json:"start_time" bson:"start_time"`
	EndTime    time.Time `json:"end_time" bson:"end_time"`
	Date       time.Time `json:"date" bson:"date"`
	TotalPrice float64   `json:"total_price" bson:"total_price"`
	Status     string    `json:"status" bson:"status"`     // "pending", "confirmed", "cancelled"
	OwnerID    int       `json:"owner_id" bson:"owner_id"` // ID del dueño de la cancha
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" bson:"updated_at"`

	// Propuesta de modificación (solicitada por el usuario, aprobada por admin)
	Pending          bool       `json:"pending" bson:"pending"`
	PendingStartTime *time.Time `json:"pending_start_time,omitempty" bson:"pending_start_time,omitempty"`
	PendingEndTime   *time.Time `json:"pending_end_time,omitempty" bson:"pending_end_time,omitempty"`
	PendingStatus    *string    `json:"pending_status,omitempty" bson:"pending_status,omitempty"`

	// Campos enriquecidos (no persistidos)
	Court *CourtSummary `json:"court,omitempty" bson:"-"`
	User  *UserSummary  `json:"user,omitempty" bson:"-"`
}

// CreateBookingRequest representa la solicitud para crear una reserva
type CreateBookingRequest struct {
	CourtID   string    `json:"court_id"`
	UserID    int       `json:"user_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Date      time.Time `json:"date"`
	OwnerID   int       `json:"owner_id"`
	// Precio por hora de la cancha (opcional, si el cliente lo envía se usará para el cálculo)
	PricePerHour float64 `json:"price_per_hour,omitempty"`
}

// UpdateBookingRequest representa la solicitud para actualizar una reserva
type UpdateBookingRequest struct {
	Status     *string    `json:"status,omitempty"`
	StartTime  *time.Time `json:"start_time,omitempty"`
	EndTime    *time.Time `json:"end_time,omitempty"`
	TotalPrice *float64   `json:"total_price,omitempty"`
}

// AdminActionRequest representa acciones administrativas
type AdminActionRequest struct {
	Action string `json:"action"` // "approve" | "reject"
}

// BookingRepository define la interfaz para el repositorio de reservas
type BookingRepository interface {
	Create(booking *Booking) error
	GetByID(id string) (*Booking, error)
	Update(id string, booking *Booking) error
	Delete(id string) error
	GetAll() ([]*Booking, error)
	GetByUserID(userID int) ([]*Booking, error)
	GetByCourtID(courtID string) ([]*Booking, error)
}

// BookingService define la interfaz para el servicio de reservas
type BookingService interface {
	CreateBooking(req *CreateBookingRequest, userID int) (*Booking, error)
	GetBookingByID(id string) (*Booking, error)
	UpdateBooking(id string, req *UpdateBookingRequest, userID int, isAdmin bool) (*Booking, error)
	DeleteBooking(id string, userID int, isAdmin bool) error
	GetAllBookings() ([]*Booking, error)
	GetUserBookings(userID int) ([]*Booking, error)
	GetCourtBookings(courtID string) ([]*Booking, error)
	// Nuevo flujo de aprobación
	RequestChange(id string, userID int, start *time.Time, end *time.Time) (*Booking, error)
	AdminAction(id string, adminID int, action string) (*Booking, error)
}
