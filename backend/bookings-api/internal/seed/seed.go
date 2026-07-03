package seed

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository"
	"bookings-api/pkg/rabbitmq"
	"fmt"
	"log"
	"os"
	"strconv"
)

// SeedCourtsIfEmpty crea canchas iniciales si la colección está vacía
func SeedCourtsIfEmpty() error {
	repo := repository.NewCourtRepository()
	count, err := repo.Count()
	if err != nil {
		return fmt.Errorf("error contando canchas: %w", err)
	}
	if count > 0 {
		log.Printf("Colección courts ya tiene %d documentos, omitiendo seed", count)
		return nil
	}

	ownerID := 1
	if v := os.Getenv("SEED_OWNER_ID"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			ownerID = parsed
		}
	}

	courts := []*domain.Court{
		{
			Name: "Cancha Central Fútbol 5", SportType: "football", Location: "Córdoba",
			Address: "Av. Colón 1200", PricePerHour: 4500, Description: "Cancha de césped sintético con iluminación",
			IsAvailable: true, OwnerID: ownerID,
		},
		{
			Name: "Club Tenis Norte", SportType: "tennis", Location: "Córdoba",
			Address: "Bv. San Juan 800", PricePerHour: 3200, Description: "Cancha de polvo de ladrillo",
			IsAvailable: true, OwnerID: ownerID,
		},
		{
			Name: "Padel Arena", SportType: "padel", Location: "Villa Allende",
			Address: "Ruta 38 km 5", PricePerHour: 5500, Description: "Cancha de pádel techada",
			IsAvailable: true, OwnerID: ownerID,
		},
		{
			Name: "Fútbol 7 Los Pinos", SportType: "football", Location: "Alta Córdoba",
			Address: "Av. Vélez Sarsfield 2100", PricePerHour: 5000, Description: "Cancha amplia para fútbol 7",
			IsAvailable: true, OwnerID: ownerID,
		},
	}

	publisher, pubErr := rabbitmq.NewPublisher()
	if pubErr != nil {
		log.Printf("Advertencia: seed sin RabbitMQ publisher: %v", pubErr)
	}

	for _, court := range courts {
		if err := repo.Create(court); err != nil {
			return fmt.Errorf("error creando cancha seed %s: %w", court.Name, err)
		}
		log.Printf("Cancha seed creada: id=%d name=%s", court.ID, court.Name)

		if publisher != nil {
			if err := publisher.PublishCRUDEvent("create", court.ID, "court"); err != nil {
				log.Printf("Advertencia: error publicando court.create para id=%d: %v", court.ID, err)
			}
		}
	}

	log.Println("Seed de canchas completado")
	return nil
}
