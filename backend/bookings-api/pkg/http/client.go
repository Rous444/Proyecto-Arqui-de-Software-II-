package httpclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient crea una nueva instancia del cliente HTTP
func NewClient() *Client {
	baseURL := getEnv("USERS_API_URL", "http://users-api:3001")
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// ValidateUserExists valida que un usuario existe llamando al endpoint de users-api
func (c *Client) ValidateUserExists(userID int) error {
	url := fmt.Sprintf("%s/api/users/%d/validate", c.baseURL, userID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("error creando request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error haciendo request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("usuario con ID %d no encontrado", userID)
	}

	if resp.StatusCode != http.StatusOK {
		var errorResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err == nil {
			return fmt.Errorf("error validando usuario: %s", errorResp["error"])
		}
		return fmt.Errorf("error validando usuario: status code %d", resp.StatusCode)
	}

	// Verificar que la respuesta contiene un usuario válido
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("error decodificando respuesta: %w", err)
	}

	exists, ok := result["exists"].(bool)
	if !ok || !exists {
		return fmt.Errorf("usuario con ID %d no encontrado", userID)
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
