package service

import (
	"fmt"
	"products-api/internal/domain"
	"products-api/internal/repository"
	"products-api/pkg/httpclient"
	"products-api/pkg/rabbitmq"
	"sync"
)

type courtService struct {
	repo       domain.CourtRepository
	publisher  *rabbitmq.Publisher
	userClient *httpclient.Client
}

// NewCourtService crea una nueva instancia del servicio de canchas
func NewCourtService() domain.CourtService {
	repo := repository.NewCourtRepository()

	publisher, err := rabbitmq.NewPublisher()
	if err != nil {
		// Log error pero continuar sin RabbitMQ
		fmt.Printf("Advertencia: Error inicializando RabbitMQ publisher: %v\n", err)
	}

	userClient := httpclient.NewClient()

	return &courtService{
		repo:       repo,
		publisher:  publisher,
		userClient: userClient,
	}
}

// CreateCourt crea una nueva cancha con validación de usuario y operaciones concurrentes
func (s *courtService) CreateCourt(req *domain.CreateCourtRequest, userID int) (*domain.Court, error) {
	// Validar que el usuario existe (operación concurrente)
	var userErr error
	var wg sync.WaitGroup
	userChan := make(chan error, 1)

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(req.OwnerID); err != nil {
			userErr = fmt.Errorf("error validando usuario: %w", err)
			userChan <- userErr
			return
		}
		userChan <- nil
	}()

	// Esperar validación de usuario
	wg.Wait()
	if err := <-userChan; err != nil {
		return nil, err
	}

	// Crear cancha
	court := &domain.Court{
		Name:         req.Name,
		SportType:    req.SportType,
		Location:     req.Location,
		Address:      req.Address,
		PricePerHour: req.PricePerHour,
		Description:  req.Description,
		ImageURL:     req.ImageURL,
		IsAvailable:  req.IsAvailable,
		OwnerID:      req.OwnerID,
	}

	if err := s.repo.Create(court); err != nil {
		return nil, err
	}

	// Publicar evento a RabbitMQ (operación concurrente)
	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("create", court.ID, "court"); err != nil {
				fmt.Printf("Error publicando evento de creación: %v\n", err)
			}
		}()
	}

	return court, nil
}

// GetCourtByID obtiene una cancha por su ID
func (s *courtService) GetCourtByID(id int) (*domain.Court, error) {
	return s.repo.GetByID(id)
}

// UpdateCourt actualiza una cancha con validación de usuario y operaciones concurrentes
func (s *courtService) UpdateCourt(id int, req *domain.UpdateCourtRequest, userID int, isAdmin bool) (*domain.Court, error) {
	// Obtener cancha existente
	court, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Validar permisos (solo el dueño o admin puede actualizar)
	if !isAdmin && court.OwnerID != userID {
		return nil, fmt.Errorf("no tienes permisos para actualizar esta cancha")
	}

	// Actualizar campos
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

	// Operaciones concurrentes: validar usuario y actualizar
	var wg sync.WaitGroup
	results := make(chan error, 2)

	// Validar usuario en goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(court.OwnerID); err != nil {
			results <- fmt.Errorf("error validando usuario: %w", err)
			return
		}
		results <- nil
	}()

	// Actualizar en goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.repo.Update(id, court); err != nil {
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

	// Obtener cancha actualizada
	updatedCourt, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Publicar evento a RabbitMQ (operación concurrente)
	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("update", updatedCourt.ID, "court"); err != nil {
				fmt.Printf("Error publicando evento de actualización: %v\n", err)
			}
		}()
	}

	return updatedCourt, nil
}

// DeleteCourt elimina una cancha con validación de permisos
func (s *courtService) DeleteCourt(id int, userID int, isAdmin bool) error {
	// Obtener cancha para validar permisos
	court, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	// Validar permisos (solo el dueño o admin puede eliminar)
	if !isAdmin && court.OwnerID != userID {
		return fmt.Errorf("no tienes permisos para eliminar esta cancha")
	}

	// Eliminar cancha
	if err := s.repo.Delete(id); err != nil {
		return err
	}

	// Publicar evento a RabbitMQ (operación concurrente)
	if s.publisher != nil {
		go func() {
			if err := s.publisher.PublishCRUDEvent("delete", id, "court"); err != nil {
				fmt.Printf("Error publicando evento de eliminación: %v\n", err)
			}
		}()
	}

	return nil
}

// GetAllCourts obtiene todas las canchas
func (s *courtService) GetAllCourts() ([]*domain.Court, error) {
	return s.repo.GetAll()
}
