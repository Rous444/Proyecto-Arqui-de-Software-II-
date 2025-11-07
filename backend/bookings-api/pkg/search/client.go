package search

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

type Court struct {
    ID           int     `json:"id"`
    Name         string  `json:"name"`
    PricePerHour float64 `json:"price_per_hour"`
    OwnerID      int     `json:"owner_id"`
}

// NewClient crea un cliente para consultar el Search API
func NewClient() *Client {
    base := getEnv("SEARCH_API_URL", "http://search-api:3003")
    return &Client{
        baseURL: base,
        httpClient: &http.Client{
            Timeout: 5 * time.Second,
        },
    }
}

func getEnv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

// GetCourt obtiene la cancha por id desde el Search API
func (c *Client) GetCourt(id string) (*Court, error) {
    url := fmt.Sprintf("%s/api/search/courts/%s", c.baseURL, id)
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("error creando request a search-api: %w", err)
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("error llamando search-api: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("cancha %s no encontrada en search-api (status %d)", id, resp.StatusCode)
    }

    var court Court
    if err := json.NewDecoder(resp.Body).Decode(&court); err != nil {
        return nil, fmt.Errorf("error decodificando respuesta de search-api: %w", err)
    }

    return &court, nil
}
