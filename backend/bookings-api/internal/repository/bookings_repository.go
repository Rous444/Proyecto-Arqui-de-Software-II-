package repository

import (
	"bookings-api/internal/domain"
	"bookings-api/pkg/db"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type bookingRepository struct {
	collection *mongo.Collection
}

// NewBookingRepository crea una nueva instancia del repositorio de reservas
func NewBookingRepository() domain.BookingRepository {
	return NewBookingRepositoryWithDB(db.DB)
}

// NewBookingRepositoryWithDB permite inyectar la base (se usa en los tests de Mongo).
func NewBookingRepositoryWithDB(database *mongo.Database) domain.BookingRepository {
	return &bookingRepository{
		collection: database.Collection("bookings"),
	}
}

// Create crea una nueva reserva en MongoDB
func (r *bookingRepository) Create(booking *domain.Booking) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	result, err := r.collection.InsertOne(ctx, booking)
	if err != nil {
		return err
	}

	// Convertir ObjectID a string
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		booking.ID = oid.Hex()
	}

	return nil
}

// GetByID obtiene una reserva por su ID
func (r *bookingRepository) GetByID(id string) (*domain.Booking, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var booking domain.Booking
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &booking, nil
}

// Update actualiza una reserva existente
func (r *bookingRepository) Update(id string, booking *domain.Booking) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	booking.UpdatedAt = time.Now()

	update := bson.M{
		"$set": bson.M{
			"court_id":           booking.CourtID,
			"user_id":            booking.UserID,
			"start_time":         booking.StartTime,
			"end_time":           booking.EndTime,
			"date":               booking.Date,
			"total_price":        booking.TotalPrice,
			"status":             booking.Status,
			"owner_id":           booking.OwnerID,
			"pending":            booking.Pending,
			"pending_start_time": booking.PendingStartTime,
			"pending_end_time":   booking.PendingEndTime,
			"pending_status":     booking.PendingStatus,
			"updated_at":         booking.UpdatedAt,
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

// Delete elimina una reserva por su ID
func (r *bookingRepository) Delete(id string) error {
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

// GetAll obtiene todas las reservas
func (r *bookingRepository) GetAll() ([]*domain.Booking, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var bookings []*domain.Booking
	if err = cursor.All(ctx, &bookings); err != nil {
		return nil, err
	}

	return bookings, nil
}

// GetByUserID obtiene las reservas de un usuario específico
func (r *bookingRepository) GetByUserID(userID int) ([]*domain.Booking, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var bookings []*domain.Booking
	if err = cursor.All(ctx, &bookings); err != nil {
		return nil, err
	}

	// Asegurar que siempre devolvemos un slice, nunca nil
	if bookings == nil {
		bookings = []*domain.Booking{}
	}

	return bookings, nil
}

// GetByCourtID obtiene las reservas activas de una cancha
func (r *bookingRepository) GetByCourtID(courtID string) ([]*domain.Booking, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"court_id": courtID,
		"status":   bson.M{"$in": []string{"pending", "confirmed"}},
	}
	opts := options.Find().SetSort(bson.D{{Key: "start_time", Value: 1}})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var bookings []*domain.Booking
	if err = cursor.All(ctx, &bookings); err != nil {
		return nil, err
	}
	if bookings == nil {
		bookings = []*domain.Booking{}
	}
	return bookings, nil
}
