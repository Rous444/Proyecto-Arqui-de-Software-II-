package service

import (
	"fmt"
	"bookings-api/internal/domain"
	"bookings-api/internal/repository"
	httpclient "bookings-api/pkg/http"
	"bookings-api/pkg/rabbitmq"
	"sync"
	"time"
)

type bookingService struct {
	repo       domain.BookingRepository
	publisher  *rabbitmq.Publisher
	userClient *httpclient.Client
}

// NewBookingService crea una nueva instancia del servicio de reservas
func NewBookingService() domain.BookingService {
	repo := repository.NewBookingRepository()

	publisher, err := rabbitmq.NewPublisher()
	if err != nil {
		// Log error pero continuar sin RabbitMQ
		fmt.Printf("Advertencia: Error inicializando RabbitMQ publisher: %v\n", err)
	}

	userClient := httpclient.NewClient()

	return &bookingService{
		repo:       repo,
		publisher:  publisher,
		userClient: userClient,
	}
}

// CreateBooking crea una nueva reserva con validación de usuario y operaciones concurrentes
// Implementa cálculo concurrente usando Go Routines, Channels y Wait Groups
func (s *bookingService) CreateBooking(req *domain.CreateBookingRequest, userID int) (*domain.Booking, error) {
	var wg sync.WaitGroup
	errors := make(chan error, 3)
	results := make(chan interface{}, 3)

	// 1. Validar que el usuario existe (goroutine)
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(req.UserID); err != nil {
			errors <- fmt.Errorf("error validando usuario: %w", err)
			return
		}
		results <- "user_validated"
	}()

	// 2. Validar que el owner existe (goroutine)
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(req.OwnerID); err != nil {
			errors <- fmt.Errorf("error validando owner: %w", err)
			return
		}
		results <- "owner_validated"
	}()

	// 3. Calcular precio total (cálculo concurrente)
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Simular cálculo de precio total (duración * precio por hora)
		time.Sleep(50 * time.Millisecond) // Simular procesamiento
		duration := req.EndTime.Sub(req.StartTime).Hours()
		// Precio base por hora (se obtendría de la cancha)
		pricePerHour := 50.0 // Valor por defecto, en producción vendría de la cancha
		totalPrice := duration * pricePerHour * 1.21 // IVA del 21%
		results <- totalPrice
	}()

	// Esperar todas las goroutines
	wg.Wait()
	close(errors)
	close(results)

	// Verificar errores
	for err := range errors {
		if err != nil {
			return nil, err
		}
	}

	// Procesar resultados
	var totalPrice float64
	for result := range results {
		switch v := result.(type) {
		case float64:
			totalPrice = v
		}
	}

	// Crear reserva con precio calculado
	booking := &domain.Booking{
		CourtID:    req.CourtID,
		UserID:     req.UserID,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Date:       req.Date,
		TotalPrice: totalPrice,
		Status:     "pending",
		OwnerID:    req.OwnerID,
	}

	if err := s.repo.Create(booking); err != nil {
		return nil, err
	}

	// Publicar evento a RabbitMQ (operación concurrente)
	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("create", booking.ID, "booking"); err != nil {
				fmt.Printf("Error publicando evento de creación: %v\n", err)
			}
		}()
	}

	return booking, nil
}

// GetBookingByID obtiene una reserva por su ID
func (s *bookingService) GetBookingByID(id string) (*domain.Booking, error) {
	return s.repo.GetByID(id)
}

// UpdateBooking actualiza una reserva con validación de usuario y operaciones concurrentes
func (s *bookingService) UpdateBooking(id string, req *domain.UpdateBookingRequest, userID int, isAdmin bool) (*domain.Booking, error) {
	// Obtener reserva existente
	booking, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Validar permisos (solo el dueño o admin puede actualizar)
	if !isAdmin && booking.OwnerID != userID {
		return nil, fmt.Errorf("no tienes permisos para actualizar esta reserva")
	}

	// Actualizar campos
	if req.Status != nil {
		booking.Status = *req.Status
	}
	if req.StartTime != nil {
		booking.StartTime = *req.StartTime
	}
	if req.EndTime != nil {
		booking.EndTime = *req.EndTime
	}
	if req.TotalPrice != nil {
		booking.TotalPrice = *req.TotalPrice
	}

	// Operaciones concurrentes: validar usuario y actualizar
	var wg sync.WaitGroup
	results := make(chan error, 2)

	// Validar usuario en goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(booking.OwnerID); err != nil {
			results <- fmt.Errorf("error validando usuario: %w", err)
			return
		}
		results <- nil
	}()

	// Actualizar en goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.repo.Update(id, booking); err != nil {
			results <- err
			return
		}
		results <- nil
	}()

	// Esperar resultados
	wg.Wait()
	close(results)

	// Verificar errores
	for err := range results {
		if err != nil {
			return nil, err
		}
	}

	// Obtener reserva actualizada
	updatedBooking, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Publicar evento a RabbitMQ (operación concurrente)
	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("update", updatedBooking.ID, "booking"); err != nil {
				fmt.Printf("Error publicando evento de actualización: %v\n", err)
			}
		}()
	}

	return updatedBooking, nil
}

// DeleteBooking elimina una reserva con validación de permisos
func (s *bookingService) DeleteBooking(id string, userID int, isAdmin bool) error {
	// Obtener reserva para validar permisos
	booking, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	// Validar permisos (solo el dueño o admin puede eliminar)
	if !isAdmin && booking.OwnerID != userID {
		return fmt.Errorf("no tienes permisos para eliminar esta reserva")
	}

	// Eliminar reserva
	if err := s.repo.Delete(id); err != nil {
		return err
	}

	// Publicar evento a RabbitMQ (operación concurrente)
	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("delete", id, "booking"); err != nil {
				fmt.Printf("Error publicando evento de eliminación: %v\n", err)
			}
		}()
	}

	return nil
}

// GetAllBookings obtiene todas las reservas
func (s *bookingService) GetAllBookings() ([]*domain.Booking, error) {
	return s.repo.GetAll()
}

