package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB inicializa la conexión a la base de datos
func InitDB() error {
	// Obtener variables de entorno con valores por defecto
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "admin")
	password := getEnv("DB_PASSWORD", "password123")
	dbname := getEnv("DB_NAME", "sports_reservations")

	// Construir la cadena de conexión
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		return fmt.Errorf("error abriendo conexión a la base de datos: %w", err)
	}

	// Verificar la conexión
	if err = DB.Ping(); err != nil {
		return fmt.Errorf("error haciendo ping a la base de datos: %w", err)
	}

	log.Println("Conexión a la base de datos establecida exitosamente")
	return nil
}

// CloseDB cierra la conexión a la base de datos
func CloseDB() error {
	if DB != nil {
		return DB.Close()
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
