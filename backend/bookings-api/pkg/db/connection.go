package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database
var Client *mongo.Client

// InitDB inicializa la conexión a MongoDB
func InitDB() error {
	// Obtener variables de entorno con valores por defecto
	host := getEnv("MONGODB_HOST", "localhost")
	port := getEnv("MONGODB_PORT", "27017")
	user := getEnv("MONGODB_USER", "")
	password := getEnv("MONGODB_PASSWORD", "")
	dbname := getEnv("MONGODB_DATABASE", "sports_reservations")

	// Construir la cadena de conexión
	var uri string
	if user != "" && password != "" {
		uri = fmt.Sprintf("mongodb://%s:%s@%s:%s/%s?authSource=admin", user, password, host, port, dbname)
	} else {
		uri = fmt.Sprintf("mongodb://%s:%s/%s", host, port, dbname)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Conectar a MongoDB
	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("error conectando a MongoDB: %w", err)
	}

	// Verificar la conexión
	if err = client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("error haciendo ping a MongoDB: %w", err)
	}

	Client = client
	DB = client.Database(dbname)

	log.Println("Conexión a MongoDB establecida exitosamente")
	return nil
}

// CloseDB cierra la conexión a MongoDB
func CloseDB() error {
	if Client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return Client.Disconnect(ctx)
	}
	return nil
}

// getEnv obtiene una variable de entorno o retorna un valor por defecto
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

