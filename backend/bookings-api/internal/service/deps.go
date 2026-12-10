package service

import httpclient "bookings-api/pkg/http"

// UserValidator es lo que los services necesitan de users-api. En producción lo
// implementa el cliente HTTP (pkg/http); en los tests, un mock en memoria.
type UserValidator interface {
	ValidateUserExists(userID int) error
	GetUserBasicInfo(userID int) (*httpclient.UserBasicInfo, error)
}

// EventPublisher es lo que los services necesitan de RabbitMQ. En producción lo
// implementa pkg/rabbitmq.Publisher; en los tests, un mock que registra eventos.
type EventPublisher interface {
	PublishCRUDEvent(eventType string, entityID interface{}, entityType string) error
}
