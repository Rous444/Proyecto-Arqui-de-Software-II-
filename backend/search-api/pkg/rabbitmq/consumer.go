package rabbitmq

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"search-api/pkg/cache"
	"search-api/pkg/solr"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	solr    *solr.Client
	cache   *cache.CacheManager
}

// errCourtNotFound indica que bookings-api ya no tiene la cancha (fue borrada
// después de publicarse el evento). Reintentar no sirve: se borra de Solr.
var errCourtNotFound = errors.New("cancha no encontrada en bookings-api")

type CRUDMessage struct {
	Operation  string `json:"operation"` // "create", "update", "delete"
	EntityID   int    `json:"entity_id"`
	EntityType string `json:"entity_type"` // "court"
}

// NewConsumer crea un nuevo consumidor de RabbitMQ
func NewConsumer(solrClient *solr.Client, cacheManager *cache.CacheManager) (*Consumer, error) {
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

	// Declarar exchange
	err = channel.ExchangeDeclare(
		"crud_events", // nombre del exchange
		"topic",       // tipo
		true,          // durable
		false,         // auto-delete
		false,         // internal
		false,         // no-wait
		nil,           // arguments
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("error declarando exchange: %w", err)
	}

	// Declarar cola
	queue, err := channel.QueueDeclare(
		"search_sync", // nombre
		true,          // durable
		false,         // delete when unused
		false,         // exclusive
		false,         // no-wait
		nil,           // arguments
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("error declarando cola: %w", err)
	}

	// Bind cola al exchange
	err = channel.QueueBind(
		queue.Name,    // nombre de la cola
		"court.*",     // routing key
		"crud_events", // exchange
		false,
		nil,
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("error haciendo bind: %w", err)
	}

	return &Consumer{
		conn:    conn,
		channel: channel,
		solr:    solrClient,
		cache:   cacheManager,
	}, nil
}

// Start inicia el consumidor
func (c *Consumer) Start(apiBaseURL string) error {
	// Prefetch 1: RabbitMQ no entrega el siguiente mensaje hasta que este
	// consumidor confirme (Ack/Nack) el anterior.
	if err := c.channel.Qos(1, 0, false); err != nil {
		return fmt.Errorf("error configurando QoS: %w", err)
	}

	msgs, err := c.channel.Consume(
		"search_sync", // cola
		"",            // consumer
		false,         // auto-ack
		false,         // exclusive
		false,         // no-local
		false,         // no-wait
		nil,           // args
	)
	if err != nil {
		return fmt.Errorf("error registrando consumidor: %w", err)
	}

	log.Println("Consumidor RabbitMQ iniciado, esperando mensajes...")

	go func() {
		for msg := range msgs {
			c.handleMessage(msg, apiBaseURL)
		}
	}()

	return nil
}

// handleMessage procesa un mensaje de RabbitMQ
func (c *Consumer) handleMessage(msg amqp.Delivery, apiBaseURL string) {
	var crudMsg CRUDMessage
	if err := json.Unmarshal(msg.Body, &crudMsg); err != nil {
		log.Printf("Error deserializando mensaje: %v", err)
		msg.Nack(false, false)
		return
	}

	log.Printf("Procesando operación: %s en entidad %s con ID %d",
		crudMsg.Operation, crudMsg.EntityType, crudMsg.EntityID)

	switch crudMsg.Operation {
	case "create", "update":
		// Obtener datos completos de la API principal
		court, err := c.fetchCourtFromAPI(apiBaseURL, crudMsg.EntityID)
		if errors.Is(err, errCourtNotFound) {
			// La cancha se borró antes de procesar este evento: se saca del índice
			// y se confirma el mensaje para no reencolarlo para siempre.
			log.Printf("Cancha %d ya no existe en bookings-api; se elimina de SolR", crudMsg.EntityID)
			if err := c.solr.DeleteDocument(fmt.Sprintf("%d", crudMsg.EntityID)); err != nil {
				log.Printf("Error eliminando de SolR: %v", err)
				msg.Nack(false, true)
				return
			}
			break
		}
		if err != nil {
			log.Printf("Error obteniendo cancha de la API: %v", err)
			msg.Nack(false, true) // Reintentar
			return
		}

		// Indexar en SolR
		if err := c.solr.IndexDocument(*court); err != nil {
			log.Printf("Error indexando en SolR: %v", err)
			msg.Nack(false, true)
			return
		}

		log.Printf("Cancha %d indexada exitosamente en SolR", crudMsg.EntityID)

	case "delete":
		// Eliminar de SolR
		if err := c.solr.DeleteDocument(fmt.Sprintf("%d", crudMsg.EntityID)); err != nil {
			log.Printf("Error eliminando de SolR: %v", err)
			msg.Nack(false, true)
			return
		}

		log.Printf("Cancha %d eliminada exitosamente de SolR", crudMsg.EntityID)
	}

	if c.cache != nil {
		c.cache.InvalidateAll()
		log.Printf("Cache de búsqueda invalidada por evento %s de cancha %d", crudMsg.Operation, crudMsg.EntityID)
	}

	msg.Ack(false) // Confirmar procesamiento
}

// fetchCourtFromAPI obtiene los datos completos de una cancha de la API principal
func (c *Consumer) fetchCourtFromAPI(baseURL string, id int) (*solr.SolrDocument, error) {
	// Por ahora, asumimos que hay una API de canchas (courts-api)
	// En producción, esto sería la API principal que gestiona las canchas
	url := fmt.Sprintf("%s/api/courts/%d", baseURL, id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errCourtNotFound
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API retornó código %d", resp.StatusCode)
	}

	var court struct {
		ID           int     `json:"id"`
		Name         string  `json:"name"`
		SportType    string  `json:"sport_type"`
		Location     string  `json:"location"`
		Address      string  `json:"address"`
		PricePerHour float64 `json:"price_per_hour"`
		Description  string  `json:"description"`
		ImageURL     string  `json:"image_url"`
		IsAvailable  bool    `json:"is_available"`
		OwnerID      int     `json:"owner_id"`
		CreatedAt    string  `json:"created_at"`
		UpdatedAt    string  `json:"updated_at"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&court); err != nil {
		return nil, err
	}

	// Parsear fechas
	createdAt, _ := time.Parse(time.RFC3339, court.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, court.UpdatedAt)

	return &solr.SolrDocument{
		ID:           fmt.Sprintf("%d", court.ID),
		Name:         court.Name,
		SportType:    court.SportType,
		Location:     court.Location,
		Address:      court.Address,
		PricePerHour: court.PricePerHour,
		Description:  court.Description,
		ImageURL:     court.ImageURL,
		IsAvailable:  court.IsAvailable,
		OwnerID:      court.OwnerID,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}, nil
}

// Close cierra las conexiones
func (c *Consumer) Close() error {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
