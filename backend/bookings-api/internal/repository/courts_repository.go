package repository

import (
	"bookings-api/internal/domain"
	"bookings-api/pkg/db"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type courtRepository struct {
	collection *mongo.Collection
	counters   *mongo.Collection
}

func NewCourtRepository() domain.CourtRepository {
	return NewCourtRepositoryWithDB(db.DB)
}

// NewCourtRepositoryWithDB permite inyectar la base (se usa en los tests de Mongo).
func NewCourtRepositoryWithDB(database *mongo.Database) domain.CourtRepository {
	return &courtRepository{
		collection: database.Collection("courts"),
		counters:   database.Collection("counters"),
	}
}

func (r *courtRepository) nextID(ctx context.Context) (int, error) {
	filter := bson.M{"_id": "court_id"}
	update := bson.M{"$inc": bson.M{"seq": 1}}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)

	var result struct {
		Seq int `bson:"seq"`
	}
	err := r.counters.FindOneAndUpdate(ctx, filter, update, opts).Decode(&result)
	if err != nil {
		return 0, fmt.Errorf("error generando ID: %w", err)
	}
	return result.Seq, nil
}

func (r *courtRepository) Create(court *domain.Court) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, err := r.nextID(ctx)
	if err != nil {
		return err
	}

	court.ID = id
	court.CreatedAt = time.Now()
	court.UpdatedAt = time.Now()

	_, err = r.collection.InsertOne(ctx, court)
	return err
}

func (r *courtRepository) GetByID(id int) (*domain.Court, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var court domain.Court
	err := r.collection.FindOne(ctx, bson.M{"id": id}).Decode(&court)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &court, nil
}

func (r *courtRepository) Update(id int, court *domain.Court) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	court.UpdatedAt = time.Now()
	update := bson.M{"$set": bson.M{
		"name":           court.Name,
		"sport_type":     court.SportType,
		"location":       court.Location,
		"address":        court.Address,
		"price_per_hour": court.PricePerHour,
		"description":    court.Description,
		"image_url":      court.ImageURL,
		"is_available":   court.IsAvailable,
		"owner_id":       court.OwnerID,
		"updated_at":     court.UpdatedAt,
	}}

	result, err := r.collection.UpdateOne(ctx, bson.M{"id": id}, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (r *courtRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := r.collection.DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (r *courtRepository) GetAll() ([]*domain.Court, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "id", Value: 1}})
	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var courts []*domain.Court
	if err = cursor.All(ctx, &courts); err != nil {
		return nil, err
	}
	if courts == nil {
		courts = []*domain.Court{}
	}
	return courts, nil
}

func (r *courtRepository) Count() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return r.collection.CountDocuments(ctx, bson.M{})
}
