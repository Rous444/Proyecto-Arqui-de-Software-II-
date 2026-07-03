package bookings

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

type OccupiedSlot struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

type Court struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	SportType    string    `json:"sport_type"`
	Location     string    `json:"location"`
	Address      string    `json:"address"`
	PricePerHour float64   `json:"price_per_hour"`
	Description  string    `json:"description"`
	ImageURL     string    `json:"image_url"`
	IsAvailable  bool      `json:"is_available"`
	OwnerID      int       `json:"owner_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func NewClient() *Client {
	base := os.Getenv("BOOKINGS_API_URL")
	if base == "" {
		base = "http://bookings-api:3002"
	}
	return &Client{
		baseURL: base,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) GetOccupiedSlots(courtID string) ([]OccupiedSlot, error) {
	url := fmt.Sprintf("%s/api/courts/%s/occupied-slots", c.baseURL, courtID)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error consultando slots ocupados: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bookings-api retornó status %d", resp.StatusCode)
	}

	var result struct {
		Slots []OccupiedSlot `json:"slots"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error decodificando slots: %w", err)
	}
	return result.Slots, nil
}

func (c *Client) ListCourts() ([]Court, error) {
	url := fmt.Sprintf("%s/api/courts", c.baseURL)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error consultando canchas: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bookings-api retornó status %d", resp.StatusCode)
	}

	var courts []Court
	if err := json.NewDecoder(resp.Body).Decode(&courts); err != nil {
		return nil, fmt.Errorf("error decodificando canchas: %w", err)
	}
	if courts == nil {
		courts = []Court{}
	}
	return courts, nil
}

func (c *Client) GetCourt(id string) (*Court, error) {
	url := fmt.Sprintf("%s/api/courts/%s", c.baseURL, id)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error consultando cancha: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bookings-api retornó status %d", resp.StatusCode)
	}

	var court Court
	if err := json.NewDecoder(resp.Body).Decode(&court); err != nil {
		return nil, fmt.Errorf("error decodificando cancha: %w", err)
	}
	return &court, nil
}
