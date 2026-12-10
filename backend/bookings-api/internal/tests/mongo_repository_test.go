package tests

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"bookings-api/internal/domain"
	"bookings-api/internal/repository"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Tests de integración contra un MongoDB real (el del docker compose).
// Usan una base aparte, sports_reservations_test, que se borra al empezar y al
// terminar, así no tocan los datos de la app. Si Mongo no está levantado, se saltean.
//
// URI por defecto: mongodb://localhost:27018 (el puerto que expone el compose).
// Desde un contenedor: MONGODB_URI=mongodb://host.docker.internal:27018
func connectTestMongo(t *testing.T) *mongo.Database {
	t.Helper()

	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27018"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri).SetServerSelectionTimeout(3*time.Second))
	if err != nil {
		t.Skipf("MongoDB no disponible en %s: %v", uri, err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		t.Skipf("MongoDB no disponible en %s: %v", uri, err)
	}

	database := client.Database("sports_reservations_test")
	_ = database.Drop(ctx)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = database.Drop(ctx)
		_ = client.Disconnect(ctx)
	})

	return database
}

func TestMongoCourtRepository_CRUD(t *testing.T) {
	repo := repository.NewCourtRepositoryWithDB(connectTestMongo(t))

	// Create: el ID sale de la colección "counters" ($inc atómico)
	court := &domain.Court{Name: "Cancha Test", SportType: "football", Location: "Córdoba", PricePerHour: 5000, IsAvailable: true, OwnerID: 1}
	if err := repo.Create(court); err != nil {
		t.Fatalf("error creando cancha: %v", err)
	}
	if court.ID != 1 {
		t.Errorf("la primera cancha debería tener ID 1, tiene %d", court.ID)
	}

	second := &domain.Court{Name: "Cancha Dos", SportType: "tennis", Location: "Córdoba", PricePerHour: 3000, OwnerID: 1}
	if err := repo.Create(second); err != nil {
		t.Fatalf("error creando segunda cancha: %v", err)
	}
	if second.ID != 2 {
		t.Errorf("la segunda cancha debería tener ID 2, tiene %d", second.ID)
	}

	// GetByID
	found, err := repo.GetByID(court.ID)
	if err != nil || found == nil {
		t.Fatalf("no se encontró la cancha creada: %v", err)
	}
	if found.Name != "Cancha Test" || found.PricePerHour != 5000 {
		t.Errorf("datos leídos incorrectos: %+v", found)
	}

	// Update
	found.Name = "Cancha Editada"
	if err := repo.Update(court.ID, found); err != nil {
		t.Fatalf("error actualizando: %v", err)
	}
	updated, _ := repo.GetByID(court.ID)
	if updated == nil || updated.Name != "Cancha Editada" {
		t.Errorf("el update no se guardó en Mongo: %+v", updated)
	}

	// GetAll y Count
	all, err := repo.GetAll()
	if err != nil || len(all) != 2 {
		t.Errorf("GetAll debería devolver 2 canchas, devolvió %d (err %v)", len(all), err)
	}
	if count, _ := repo.Count(); count != 2 {
		t.Errorf("Count debería ser 2, es %d", count)
	}

	// Delete
	if err := repo.Delete(court.ID); err != nil {
		t.Fatalf("error borrando: %v", err)
	}
	if deleted, _ := repo.GetByID(court.ID); deleted != nil {
		t.Error("la cancha borrada sigue existiendo")
	}
	if err := repo.Delete(court.ID); !errors.Is(err, mongo.ErrNoDocuments) {
		t.Errorf("borrar una cancha inexistente debería dar ErrNoDocuments, dio %v", err)
	}
}

func TestMongoBookingRepository_CreateYBuscar(t *testing.T) {
	repo := repository.NewBookingRepositoryWithDB(connectTestMongo(t))

	start := time.Now().Add(24 * time.Hour).Truncate(time.Hour)
	active := &domain.Booking{CourtID: "1", UserID: 7, StartTime: start, EndTime: start.Add(time.Hour), Date: start, TotalPrice: 4000, Status: "pending"}
	if err := repo.Create(active); err != nil {
		t.Fatalf("error creando reserva: %v", err)
	}
	if len(active.ID) != 24 {
		t.Errorf("Mongo debería asignar un ObjectID en hex (24 caracteres), quedó %q", active.ID)
	}

	cancelled := &domain.Booking{CourtID: "1", UserID: 7, StartTime: start.Add(2 * time.Hour), EndTime: start.Add(3 * time.Hour), Date: start, TotalPrice: 4000, Status: "cancelled"}
	if err := repo.Create(cancelled); err != nil {
		t.Fatalf("error creando reserva cancelada: %v", err)
	}

	found, err := repo.GetByID(active.ID)
	if err != nil || found == nil || found.UserID != 7 {
		t.Fatalf("no se leyó bien la reserva: %+v (err %v)", found, err)
	}

	// GetByCourtID solo trae reservas activas (pending/confirmed)
	byCourt, err := repo.GetByCourtID("1")
	if err != nil || len(byCourt) != 1 {
		t.Errorf("GetByCourtID debería devolver 1 reserva activa, devolvió %d (err %v)", len(byCourt), err)
	}

	byUser, err := repo.GetByUserID(7)
	if err != nil || len(byUser) != 2 {
		t.Errorf("GetByUserID debería devolver 2 reservas, devolvió %d (err %v)", len(byUser), err)
	}

	if _, err := repo.GetByID("no-es-un-objectid"); err == nil {
		t.Error("un ID que no es ObjectID debería dar error")
	}
}
