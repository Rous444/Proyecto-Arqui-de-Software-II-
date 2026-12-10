package rabbitmq

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewPublisher crea una nueva instancia del publisher de RabbitMQ
func NewPublisher() (*Publisher, error) {
	host := getEnv("RABBITMQ_HOST", "localhost")
	port := getEnv("RABBITMQ_PORT", "5672")
	user := getEnv("RABBITMQ_USER", "guest")
	password := getEnv("RABBITMQ_PASSWORD", "guest")

	url := fmt.Sprintf("amqp://%s:%s@%s:%s/", user, password, host, port)

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("error conectando a RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("error abriendo canal: %w", err)
	}

	// Declarar exchange (topic) estándar para CRUD entre microservicios
	exchangeName := "crud_events"
	err = channel.ExchangeDeclare(
		exchangeName, // name
		"topic",      // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("error declarando exchange: %w", err)
	}

	log.Println("Publisher de RabbitMQ inicializado exitosamente")

	return &Publisher{
		conn:    conn,
		channel: channel,
	}, nil
}

// PublishCRUDEvent publica un evento CRUD a RabbitMQ
func (p *Publisher) PublishCRUDEvent(eventType string, entityID interface{}, entityType string) error {
	// Usar formato estándar esperado por consumidores: operation, entity_id, entity_type
	event := map[string]interface{}{
		"operation":   eventType,
		"entity_id":   entityID,
		"entity_type": entityType,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("error serializando evento: %w", err)
	}

	// Routing key: <entity_type>.<operation> (ej: court.create, booking.update)
	routingKey := fmt.Sprintf("%s.%s", entityType, eventType)
	exchangeName := "crud_events"

	err = p.channel.Publish(
		exchangeName, // exchange
		routingKey,   // routing key
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType: "application/json",
			// Persistent: el mensaje se guarda en disco; junto con la cola durable,
			// sobrevive a un reinicio de RabbitMQ.
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)

	if err != nil {
		return fmt.Errorf("error publicando mensaje: %w", err)
	}

	log.Printf("Evento publicado: %s - %s (ID: %v)", eventType, entityType, entityID)
	return nil
}

// Close cierra la conexión a RabbitMQ
func (p *Publisher) Close() error {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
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

