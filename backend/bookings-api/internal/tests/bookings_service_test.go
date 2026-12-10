package tests

import (
	"fmt"
	"testing"
	"time"

	"bookings-api/internal/domain"
	"bookings-api/internal/service"
	httpclient "bookings-api/pkg/http"
)

// Mocks en memoria: reemplazan a MongoDB y a users-api para probar el service.

type mockBookingRepo struct {
	bookings map[string]*domain.Booking
	nextID   int
}

func (m *mockBookingRepo) Create(b *domain.Booking) error {
	m.nextID++
	b.ID = fmt.Sprintf("b%d", m.nextID)
	copy := *b
	m.bookings[b.ID] = &copy
	return nil
}

func (m *mockBookingRepo) GetByID(id string) (*domain.Booking, error) {
	if b, ok := m.bookings[id]; ok {
		copy := *b
		return &copy, nil
	}
	return nil, nil
}

func (m *mockBookingRepo) Update(id string, b *domain.Booking) error {
	copy := *b
	m.bookings[id] = &copy
	return nil
}

func (m *mockBookingRepo) Delete(id string) error                     { delete(m.bookings, id); return nil }
func (m *mockBookingRepo) GetAll() ([]*domain.Booking, error)         { return nil, nil }
func (m *mockBookingRepo) GetByUserID(int) ([]*domain.Booking, error) { return nil, nil }

func (m *mockBookingRepo) GetByCourtID(courtID string) ([]*domain.Booking, error) {
	var out []*domain.Booking
	for _, b := range m.bookings {
		if b.CourtID == courtID {
			out = append(out, b)
		}
	}
	return out, nil
}

type mockCourtRepo struct{ court *domain.Court }

func (m *mockCourtRepo) GetByID(id int) (*domain.Court, error) {
	if m.court != nil && m.court.ID == id {
		return m.court, nil
	}
	return nil, nil
}
func (m *mockCourtRepo) Create(*domain.Court) error       { return nil }
func (m *mockCourtRepo) Update(int, *domain.Court) error  { return nil }
func (m *mockCourtRepo) Delete(int) error                 { return nil }
func (m *mockCourtRepo) GetAll() ([]*domain.Court, error) { return nil, nil }
func (m *mockCourtRepo) Count() (int64, error)            { return 1, nil }

// mockUsers simula users-api: solo existen los IDs cargados.
type mockUsers struct{ existing map[int]bool }

func (m *mockUsers) ValidateUserExists(id int) error {
	if !m.existing[id] {
		return fmt.Errorf("usuario con ID %d no encontrado", id)
	}
	return nil
}

func (m *mockUsers) GetUserBasicInfo(id int) (*httpclient.UserBasicInfo, error) {
	return &httpclient.UserBasicInfo{ID: id}, nil
}

// Cancha 10 de $4000 por hora, del owner 2. El usuario 1 es el que reserva.
func setup() (domain.BookingService, *mockBookingRepo) {
	repo := &mockBookingRepo{bookings: map[string]*domain.Booking{}}
	courts := &mockCourtRepo{court: &domain.Court{ID: 10, PricePerHour: 4000, IsAvailable: true, OwnerID: 2}}
	users := &mockUsers{existing: map[int]bool{1: true, 2: true}}
	return service.NewBookingServiceWithDeps(repo, courts, users), repo
}

var start = time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)

func reserva(desde, hasta time.Time) *domain.CreateBookingRequest {
	return &domain.CreateBookingRequest{CourtID: "10", UserID: 1, StartTime: desde, EndTime: hasta}
}

func TestCreateBooking_CalculaPrecioYQuedaPendiente(t *testing.T) {
	svc, repo := setup()

	b, err := svc.CreateBooking(reserva(start, start.Add(90*time.Minute)), 1)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if b.TotalPrice != 6000 {
		t.Errorf("1,5 horas a $4000 son $6000, obtuvo %v", b.TotalPrice)
	}
	if b.Status != "pending" {
		t.Errorf("estado esperado pending, obtuvo %q", b.Status)
	}
	if len(repo.bookings) != 1 {
		t.Error("la reserva debería haberse guardado")
	}
}

func TestCreateBooking_UsuarioInexistente(t *testing.T) {
	svc, repo := setup()

	req := reserva(start, start.Add(time.Hour))
	req.UserID = 99
	if _, err := svc.CreateBooking(req, 99); err == nil {
		t.Fatal("se esperaba error: el usuario no existe en users-api")
	}
	if len(repo.bookings) != 0 {
		t.Error("no se debe guardar la reserva")
	}
}

func TestCreateBooking_HorarioOcupado(t *testing.T) {
	svc, _ := setup()
	svc.CreateBooking(reserva(start, start.Add(time.Hour)), 1)

	// 18:30 a 19:30 se superpone con la reserva de 18 a 19
	if _, err := svc.CreateBooking(reserva(start.Add(30*time.Minute), start.Add(90*time.Minute)), 1); err == nil {
		t.Fatal("se esperaba error por horario ocupado")
	}
}

func TestAdminAction_AprobarConfirmaLaReserva(t *testing.T) {
	svc, _ := setup()
	b, _ := svc.CreateBooking(reserva(start, start.Add(time.Hour)), 1)

	approved, err := svc.AdminAction(b.ID, 5, "approve")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if approved.Status != "confirmed" {
		t.Errorf("estado esperado confirmed, obtuvo %q", approved.Status)
	}
}
