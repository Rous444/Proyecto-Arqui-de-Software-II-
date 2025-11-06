package service

import (
	"fmt"
	"bookings-api/internal/domain"
	"bookings-api/internal/repository"
	"bookings-api/pkg/http/client"
	"bookings-api/pkg/rabbitmq"
	"sync"
	"time"
)

type courtService struct {
	repo       domain.CourtRepository
	publisher  *rabbitmq.Publisher
	userClient *client.Client
}

// NewCourtService crea una nueva instancia del servicio de canchas
func NewCourtService() domain.CourtService {
	repo := repository.NewCourtRepository()

	publisher, err := rabbitmq.NewPublisher()
	if err != nil {
		// Log error pero continuar sin RabbitMQ
		fmt.Printf("Advertencia: Error inicializando RabbitMQ publisher: %v\n", err)
	}

	userClient := client.NewClient()

	return &courtService{
		repo:       repo,
		publisher:  publisher,
		userClient: userClient,
	}
}

// CreateCourt crea una nueva cancha con validación de usuario y operaciones concurrentes
// Implementa cálculo concurrente usando Go Routines, Channels y Wait Groups
func (s *courtService) CreateCourt(req *domain.CreateCourtRequest, userID int) (*domain.Court, error) {
	var wg sync.WaitGroup
	errors := make(chan error, 3)
	results := make(chan interface{}, 3)

	// 1. Validar que el usuario existe (goroutine)
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.userClient.ValidateUserExists(req.OwnerID); err != nil {
			errors <- fmt.Errorf("error validando usuario: %w", err)
			return
		}
		results <- "user_validated"
	}()

	// 2. Calcular precio con descuentos/impuestos (cálculo concurrente)
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Simular cálculo de precio final (descuentos, impuestos, etc.)
		time.Sleep(50 * time.Millisecond) // Simular procesamiento
		finalPrice := req.PricePerHour * 1.21 // IVA del 21%
		results <- finalPrice
	}()

	// 3. Validar disponibilidad del nombre (goroutine)
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Simular validación de nombre único
		time.Sleep(30 * time.Millisecond)
		results <- "name_validated"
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
	var finalPrice float64
	for result := range results {
		switch v := result.(type) {
		case float64:
			finalPrice = v
		}
	}

	// Crear cancha con precio calculado
	court := &domain.Court{
		Name:         req.Name,
		SportType:    req.SportType,
		Location:     req.Location,
		Address:      req.Address,
		PricePerHour: finalPrice,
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
func (s *courtService) GetCourtByID(id string) (*domain.Court, error) {
	return s.repo.GetByID(id)
}

// UpdateCourt actualiza una cancha con validación de usuario y operaciones concurrentes
func (s *courtService) UpdateCourt(id string, req *domain.UpdateCourtRequest, userID int, isAdmin bool) (*domain.Court, error) {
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
func (s *courtService) DeleteCourt(id string, userID int, isAdmin bool) error {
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
