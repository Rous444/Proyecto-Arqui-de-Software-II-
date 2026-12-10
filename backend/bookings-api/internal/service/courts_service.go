package service

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository"
	httpclient "bookings-api/pkg/http"
	"bookings-api/pkg/rabbitmq"
	"errors"
	"fmt"
	"strconv"
	"sync"
)

type courtService struct {
	repo        domain.CourtRepository
	bookingRepo domain.BookingRepository
	publisher   EventPublisher
	userClient  UserValidator
}

func NewCourtService() domain.CourtService {
	// Si RabbitMQ no está disponible, el service funciona igual pero sin publicar.
	// Ojo: un *Publisher nil guardado en la interfaz no es una interfaz nil, por
	// eso solo se asigna cuando se creó bien.
	var publisher EventPublisher
	if p, err := rabbitmq.NewPublisher(); err != nil {
		fmt.Printf("Advertencia: Error inicializando RabbitMQ publisher (courts): %v\n", err)
	} else if p != nil {
		publisher = p
	}
	return NewCourtServiceWithDeps(
		repository.NewCourtRepository(),
		repository.NewBookingRepository(),
		publisher,
		httpclient.NewClient(),
	)
}

// NewCourtServiceWithDeps recibe las dependencias desde afuera (inyección de
// dependencias), así los tests pueden pasar mocks de Mongo, RabbitMQ y users-api.
func NewCourtServiceWithDeps(repo domain.CourtRepository, bookingRepo domain.BookingRepository, publisher EventPublisher, userClient UserValidator) domain.CourtService {
	return &courtService{
		repo:        repo,
		bookingRepo: bookingRepo,
		publisher:   publisher,
		userClient:  userClient,
	}
}

func (s *courtService) CreateCourt(req *domain.CreateCourtRequest, userID int, isAdmin bool) (*domain.Court, error) {
	if req.Name == "" || req.SportType == "" || req.Location == "" {
		return nil, errors.New("name, sport_type y location son requeridos")
	}
	if req.PricePerHour <= 0 {
		return nil, errors.New("price_per_hour debe ser mayor a 0")
	}

	ownerID := req.OwnerID
	if !isAdmin {
		ownerID = userID
	}
	if ownerID <= 0 {
		return nil, errors.New("owner_id inválido")
	}

	type stepResult struct {
		err error
	}
	results := make(chan stepResult, 2)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		results <- stepResult{err: s.userClient.ValidateUserExists(ownerID)}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if !isAdmin && ownerID != userID {
			results <- stepResult{err: errors.New("no tienes permisos para crear canchas para otro owner")}
			return
		}
		results <- stepResult{err: nil}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.err != nil {
			return nil, r.err
		}
	}

	court := &domain.Court{
		Name:         req.Name,
		SportType:    req.SportType,
		Location:     req.Location,
		Address:      req.Address,
		PricePerHour: req.PricePerHour,
		Description:  req.Description,
		ImageURL:     req.ImageURL,
		IsAvailable:  req.IsAvailable,
		OwnerID:      ownerID,
	}

	if err := s.repo.Create(court); err != nil {
		return nil, err
	}

	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("create", court.ID, "court"); err != nil {
				fmt.Printf("Error publicando evento court.create: %v\n", err)
			}
		}()
	}

	return court, nil
}

func (s *courtService) GetCourtByID(id int) (*domain.Court, error) {
	court, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if court == nil {
		return nil, errors.New("cancha no encontrada")
	}
	return court, nil
}

func (s *courtService) UpdateCourt(id int, req *domain.UpdateCourtRequest, userID int, isAdmin bool) (*domain.Court, error) {
	court, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if court == nil {
		return nil, errors.New("cancha no encontrada")
	}
	if !isAdmin && court.OwnerID != userID {
		return nil, errors.New("no tienes permisos para actualizar esta cancha")
	}

	if req.Name != nil {
		court.Name = *req.Name
	}
	if req.SportType != nil {
		court.SportType = *req.SportType
	}
	if req.Location != nil {
		court.Location = *req.Location
	}
	if req.Address != nil {
		court.Address = *req.Address
	}
	if req.PricePerHour != nil {
		if *req.PricePerHour <= 0 {
			return nil, errors.New("price_per_hour debe ser mayor a 0")
		}
		court.PricePerHour = *req.PricePerHour
	}
	if req.Description != nil {
		court.Description = *req.Description
	}
	if req.ImageURL != nil {
		court.ImageURL = *req.ImageURL
	}
	if req.IsAvailable != nil {
		court.IsAvailable = *req.IsAvailable
	}

	// Primero se valida el owner contra users-api y recién después se escribe:
	// si el owner no existe, la cancha no se modifica.
	if err := s.userClient.ValidateUserExists(court.OwnerID); err != nil {
		return nil, fmt.Errorf("error validando owner: %w", err)
	}

	if err := s.repo.Update(id, court); err != nil {
		return nil, err
	}

	updated, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("update", id, "court"); err != nil {
				fmt.Printf("Error publicando evento court.update: %v\n", err)
			}
		}()
	}

	return updated, nil
}

func (s *courtService) DeleteCourt(id int, userID int, isAdmin bool) error {
	court, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if court == nil {
		return errors.New("cancha no encontrada")
	}
	if !isAdmin && court.OwnerID != userID {
		return errors.New("no tienes permisos para eliminar esta cancha")
	}

	if err := s.userClient.ValidateUserExists(court.OwnerID); err != nil {
		return fmt.Errorf("error validando owner: %w", err)
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("delete", id, "court"); err != nil {
				fmt.Printf("Error publicando evento court.delete: %v\n", err)
			}
		}()
	}

	return nil
}

func (s *courtService) GetAllCourts() ([]*domain.Court, error) {
	return s.repo.GetAll()
}

func (s *courtService) GetOccupiedSlots(courtID int) ([]domain.OccupiedSlot, error) {
	bookings, err := s.bookingRepo.GetByCourtID(strconv.Itoa(courtID))
	if err != nil {
		return nil, err
	}
	slots := make([]domain.OccupiedSlot, 0, len(bookings))
	for _, b := range bookings {
		slots = append(slots, domain.OccupiedSlot{
			StartTime: b.StartTime,
			EndTime:   b.EndTime,
		})
	}
	return slots, nil
}
