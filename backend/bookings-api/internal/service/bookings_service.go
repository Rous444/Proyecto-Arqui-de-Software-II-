package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository"
	httpclient "bookings-api/pkg/http"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
)

type bookingService struct {
	repo       domain.BookingRepository
	courtRepo  domain.CourtRepository
	userClient UserValidator
}

// NewBookingService crea una nueva instancia del servicio de reservas
func NewBookingService() domain.BookingService {
	return NewBookingServiceWithDeps(
		repository.NewBookingRepository(),
		repository.NewCourtRepository(),
		httpclient.NewClient(),
	)
}

// NewBookingServiceWithDeps recibe las dependencias desde afuera (inyección de
// dependencias), así los tests pueden pasar repositorios y un users-api simulados.
func NewBookingServiceWithDeps(repo domain.BookingRepository, courtRepo domain.CourtRepository, userClient UserValidator) domain.BookingService {
	return &bookingService{
		repo:       repo,
		courtRepo:  courtRepo,
		userClient: userClient,
	}
}

type calcResult struct {
	totalPrice float64
	err        error
}

// CreateBooking crea una reserva con validación concurrente (goroutines + channel + WaitGroup)
func (s *bookingService) CreateBooking(req *domain.CreateBookingRequest, userID int) (*domain.Booking, error) {
	if userID <= 0 {
		return nil, errors.New("usuario no autenticado")
	}

	courtID, err := strconv.Atoi(req.CourtID)
	if err != nil {
		return nil, errors.New("court_id inválido")
	}

	court, err := s.courtRepo.GetByID(courtID)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo cancha: %w", err)
	}
	if court == nil {
		return nil, errors.New("cancha no encontrada")
	}
	if !court.IsAvailable {
		return nil, errors.New("la cancha no está disponible para reservas")
	}

	results := make(chan calcResult, 3)
	var wg sync.WaitGroup

	// Goroutine 1: validar usuario que reserva
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(req.UserID); err != nil {
			results <- calcResult{err: fmt.Errorf("error validando usuario: %w", err)}
			return
		}
		results <- calcResult{}
	}()

	// Goroutine 2: validar owner de la cancha
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(court.OwnerID); err != nil {
			results <- calcResult{err: fmt.Errorf("error validando owner: %w", err)}
			return
		}
		results <- calcResult{}
	}()

	// Goroutine 3: calcular precio total según duración
	wg.Add(1)
	go func() {
		defer wg.Done()
		duration := req.EndTime.Sub(req.StartTime).Hours()
		if duration <= 0 {
			results <- calcResult{err: errors.New("duración de reserva inválida")}
			return
		}
		pricePerHour := court.PricePerHour
		if pricePerHour <= 0 {
			results <- calcResult{err: errors.New("precio por hora de la cancha no configurado")}
			return
		}
		results <- calcResult{totalPrice: pricePerHour * duration}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var totalPrice float64
	for r := range results {
		if r.err != nil {
			return nil, r.err
		}
		if r.totalPrice > 0 {
			totalPrice = r.totalPrice
		}
	}

	if err := s.checkSlotConflict(req.CourtID, req.StartTime, req.EndTime, ""); err != nil {
		return nil, err
	}

	booking := &domain.Booking{
		CourtID:    req.CourtID,
		UserID:     req.UserID,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Date:       req.Date,
		TotalPrice: totalPrice,
		Status:     "pending",
		OwnerID:    court.OwnerID,
	}

	if err := s.repo.Create(booking); err != nil {
		return nil, err
	}

	s.enrichBooking(booking, false)
	return booking, nil
}

func (s *bookingService) enrichBooking(booking *domain.Booking, includeUser bool) {
	if booking == nil {
		return
	}
	courtID, err := strconv.Atoi(booking.CourtID)
	if err == nil {
		if court, err := s.courtRepo.GetByID(courtID); err == nil && court != nil {
			booking.Court = &domain.CourtSummary{
				ID:          court.ID,
				Name:        court.Name,
				Location:    court.Location,
				Description: court.Description,
				SportType:   court.SportType,
			}
		}
	}
	if includeUser {
		if info, err := s.userClient.GetUserBasicInfo(booking.UserID); err == nil && info != nil {
			booking.User = &domain.UserSummary{
				ID:    info.ID,
				Name:  info.Name,
				Email: info.Email,
			}
		}
	}
}

func (s *bookingService) enrichBookings(bookings []*domain.Booking, includeUser bool) {
	for _, b := range bookings {
		s.enrichBooking(b, includeUser)
	}
}

func (s *bookingService) checkSlotConflict(courtID string, start, end time.Time, excludeID string) error {
	if err := validateBookingTimeRange(start, end); err != nil {
		return err
	}

	existing, err := s.repo.GetByCourtID(courtID)
	if err != nil {
		return fmt.Errorf("error verificando disponibilidad: %w", err)
	}
	for _, b := range existing {
		if excludeID != "" && b.ID == excludeID {
			continue
		}
		if start.Before(b.EndTime) && end.After(b.StartTime) {
			return errors.New("el horario seleccionado ya está reservado")
		}
	}
	return nil
}

func validateBookingTimeRange(start, end time.Time) error {
	if !end.After(start) {
		return errors.New("el horario hasta debe ser posterior al horario desde")
	}
	return nil
}

// GetBookingByID obtiene una reserva por su ID
func (s *bookingService) GetBookingByID(id string) (*domain.Booking, error) {
	booking, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, errors.New("reserva no encontrada")
	}
	s.enrichBooking(booking, false)
	return booking, nil
}

// UpdateBooking actualiza una reserva. Antes de escribir valida, en paralelo,
// que el owner exista en users-api y que el nuevo horario esté libre; recién si
// las dos validaciones pasan se guarda el cambio.
func (s *bookingService) UpdateBooking(id string, req *domain.UpdateBookingRequest, userID int, isAdmin bool) (*domain.Booking, error) {
	booking, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, errors.New("reserva no encontrada")
	}

	if !isAdmin && booking.OwnerID != userID && booking.UserID != userID {
		return nil, fmt.Errorf("no tienes permisos para actualizar esta reserva")
	}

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

	var wg sync.WaitGroup
	results := make(chan error, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(booking.OwnerID); err != nil {
			results <- fmt.Errorf("error validando owner: %w", err)
			return
		}
		results <- nil
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if req.StartTime != nil || req.EndTime != nil {
			results <- s.checkSlotConflict(booking.CourtID, booking.StartTime, booking.EndTime, id)
			return
		}
		results <- nil
	}()

	wg.Wait()
	close(results)

	for err := range results {
		if err != nil {
			return nil, err
		}
	}

	if err := s.repo.Update(id, booking); err != nil {
		return nil, err
	}

	updatedBooking, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	s.enrichBooking(updatedBooking, false)
	return updatedBooking, nil
}

// RequestChange: usuario solicita modificacion (horarios). No confirma, solo marca pending.
func (s *bookingService) RequestChange(id string, userID int, start *time.Time, end *time.Time) (*domain.Booking, error) {
	booking, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, errors.New("booking not found")
	}
	if booking.UserID != userID {
		return nil, errors.New("not allowed to request change")
	}
	if booking.Pending {
		return nil, errors.New("there is already a pending change request")
	}

	if start != nil && end != nil {
		if err := s.checkSlotConflict(booking.CourtID, *start, *end, id); err != nil {
			return nil, err
		}
	}

	booking.Pending = true
	booking.PendingStartTime = start
	booking.PendingEndTime = end
	status := booking.Status
	booking.PendingStatus = &status
	booking.UpdatedAt = time.Now()
	if err := s.repo.Update(id, booking); err != nil {
		return nil, err
	}
	s.enrichBooking(booking, false)
	return booking, nil
}

// AdminAction: admin aprueba o rechaza la modificacion solicitada
func (s *bookingService) AdminAction(id string, adminID int, action string) (*domain.Booking, error) {
	if adminID <= 0 {
		return nil, errors.New("admin no autenticado")
	}

	booking, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, errors.New("booking not found")
	}

	if !booking.Pending {
		switch action {
		case "approve":
			booking.Status = "confirmed"
			booking.UpdatedAt = time.Now()
			if err := s.repo.Update(id, booking); err != nil {
				return nil, err
			}
			s.enrichBooking(booking, true)
			return booking, nil
		case "reject":
			booking.Status = "cancelled"
			booking.UpdatedAt = time.Now()
			if err := s.repo.Update(id, booking); err != nil {
				return nil, err
			}
			s.enrichBooking(booking, true)
			return booking, nil
		default:
			return nil, errors.New("no pending request")
		}
	}

	switch action {
	case "approve":
		if booking.PendingStartTime != nil {
			booking.StartTime = *booking.PendingStartTime
		}
		if booking.PendingEndTime != nil {
			booking.EndTime = *booking.PendingEndTime
		}
		if err := s.checkSlotConflict(booking.CourtID, booking.StartTime, booking.EndTime, id); err != nil {
			return nil, err
		}
		booking.Status = "confirmed"
	case "reject":
		// descartar cambios
	default:
		return nil, errors.New("unknown action")
	}

	booking.Pending = false
	booking.PendingStartTime = nil
	booking.PendingEndTime = nil
	booking.PendingStatus = nil
	booking.UpdatedAt = time.Now()
	if err := s.repo.Update(id, booking); err != nil {
		return nil, err
	}
	s.enrichBooking(booking, true)
	return booking, nil
}

// DeleteBooking elimina una reserva con validacion de permisos y del owner
func (s *bookingService) DeleteBooking(id string, userID int, isAdmin bool) error {
	booking, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if booking == nil {
		return errors.New("reserva no encontrada")
	}

	if !isAdmin && booking.OwnerID != userID && booking.UserID != userID {
		return fmt.Errorf("no tienes permisos para eliminar esta reserva")
	}

	if err := s.userClient.ValidateUserExists(booking.OwnerID); err != nil {
		return fmt.Errorf("error validando owner: %w", err)
	}

	return s.repo.Delete(id)
}

// GetAllBookings obtiene todas las reservas
func (s *bookingService) GetAllBookings() ([]*domain.Booking, error) {
	bookings, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}
	s.enrichBookings(bookings, true)
	return bookings, nil
}

// GetUserBookings obtiene las reservas de un usuario especifico
func (s *bookingService) GetUserBookings(userID int) ([]*domain.Booking, error) {
	bookings, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	s.enrichBookings(bookings, false)
	return bookings, nil
}

// GetCourtBookings obtiene reservas activas de una cancha
func (s *bookingService) GetCourtBookings(courtID string) ([]*domain.Booking, error) {
	bookings, err := s.repo.GetByCourtID(courtID)
	if err != nil {
		return nil, err
	}
	s.enrichBookings(bookings, false)
	return bookings, nil
}
