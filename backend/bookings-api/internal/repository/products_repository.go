package repository

import (
	"context"
	"bookings-api/internal/domain"
	"bookings-api/pkg/db"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type courtRepository struct {
	collection *mongo.Collection
}

// NewCourtRepository crea una nueva instancia del repositorio de canchas
func NewCourtRepository() domain.CourtRepository {
	return &courtRepository{
		collection: db.DB.Collection("courts"),
	}
}

// Create crea una nueva cancha en MongoDB
func (r *courtRepository) Create(court *domain.Court) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	court.CreatedAt = time.Now()
	court.UpdatedAt = time.Now()

	result, err := r.collection.InsertOne(ctx, court)
	if err != nil {
		return err
	}

	// Convertir ObjectID a string
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		court.ID = oid.Hex()
	}

	return nil
}

// GetByID obtiene una cancha por su ID
func (r *courtRepository) GetByID(id string) (*domain.Court, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var court domain.Court
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&court)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &court, nil
}

// Update actualiza una cancha existente
func (r *courtRepository) Update(id string, court *domain.Court) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	court.UpdatedAt = time.Now()

	update := bson.M{
		"$set": bson.M{
			"name":          court.Name,
			"sport_type":    court.SportType,
			"location":      court.Location,
			"address":       court.Address,
			"price_per_hour": court.PricePerHour,
			"description":   court.Description,
			"image_url":     court.ImageURL,
			"is_available":  court.IsAvailable,
			"owner_id":      court.OwnerID,
			"updated_at":    court.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// Delete elimina una cancha por su ID
func (r *courtRepository) Delete(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// GetAll obtiene todas las canchas
func (r *courtRepository) GetAll() ([]*domain.Court, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var courts []*domain.Court
	if err = cursor.All(ctx, &courts); err != nil {
		return nil, err
	}

	return courts, nil
}

