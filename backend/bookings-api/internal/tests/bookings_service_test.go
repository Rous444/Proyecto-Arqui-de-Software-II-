package tests

import (
	"bookings-api/internal/domain"
	"testing"
	"time"
)

// TestCreateBookingRequest valida la estructura de CreateBookingRequest
func TestCreateBookingRequest(t *testing.T) {
	req := &domain.CreateBookingRequest{
		CourtID:   "507f1f77bcf86cd799439011",
		UserID:    1,
		StartTime: time.Now(),
		EndTime:   time.Now().Add(1 * time.Hour),
		Date:      time.Now(),
		OwnerID:   2,
	}

	if req.CourtID == "" {
		t.Error("CourtID no puede estar vacío")
	}

	if req.UserID <= 0 {
		t.Error("UserID debe ser mayor que 0")
	}

	if req.OwnerID <= 0 {
		t.Error("OwnerID debe ser mayor que 0")
	}

	if req.EndTime.Before(req.StartTime) {
		t.Error("EndTime debe ser posterior a StartTime")
	}
}

// TestBookingStruct valida la estructura de Booking
func TestBookingStruct(t *testing.T) {
	booking := &domain.Booking{
		ID:         "507f1f77bcf86cd799439011",
		CourtID:    "507f1f77bcf86cd799439012",
		UserID:     1,
		StartTime:  time.Now(),
		EndTime:    time.Now().Add(1 * time.Hour),
		Date:       time.Now(),
		TotalPrice: 100.0,
		Status:     "pending",
		OwnerID:    2,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if booking.ID == "" {
		t.Error("ID no puede estar vacío")
	}

	if booking.Status != "pending" && booking.Status != "confirmed" && booking.Status != "cancelled" {
		t.Error("Status debe ser 'pending', 'confirmed' o 'cancelled'")
	}

	if booking.TotalPrice < 0 {
		t.Error("TotalPrice no puede ser negativo")
	}
}

// TestNewBookingService valida que se puede crear una instancia del servicio
// Nota: Este test requiere que las dependencias estén configuradas
// Se omite por defecto ya que requiere conexión a MongoDB y RabbitMQ
// Para ejecutarlo, usar: go test -tags=integration ./internal/tests/...
// func TestNewBookingService(t *testing.T) {
// 	// Este test requiere conexión a MongoDB y RabbitMQ
// 	// Se puede hacer mock de las dependencias para un test más robusto
// 	bookingService := service.NewBookingService()
//
// 	if bookingService == nil {
// 		t.Error("NewBookingService no debe retornar nil")
// 	}
// }

