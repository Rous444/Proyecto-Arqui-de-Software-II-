package solr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Client struct {
	baseURL string
	core    string
	client  *http.Client
}

type SolrDocument struct {
	ID           string    `json:"id"`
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

type SolrResponse struct {
	Response struct {
		NumFound int            `json:"numFound"`
		Start    int            `json:"start"`
		Docs     []SolrDocument `json:"docs"`
	} `json:"response"`
}

type SolrUpdateResponse struct {
	ResponseHeader struct {
		Status int `json:"status"`
	} `json:"responseHeader"`
}

// NewClient crea un nuevo cliente de SolR
func NewClient() *Client {
	host := getEnv("SOLR_HOST", "localhost")
	port := getEnv("SOLR_PORT", "8983")
	core := getEnv("SOLR_CORE", "courts")

	return &Client{
		baseURL: fmt.Sprintf("http://%s:%s/solr/%s", host, port, core),
		core:    core,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CreateCore crea el core de SolR si no existe
func (c *Client) CreateCore() error {
	// Verificar si el core existe
	url := fmt.Sprintf("http://%s:%s/solr/admin/cores?action=STATUS&core=%s",
		getEnv("SOLR_HOST", "localhost"),
		getEnv("SOLR_PORT", "8983"),
		c.core)

	resp, err := c.client.Get(url)
	if err != nil {
		return fmt.Errorf("error verificando core: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		// Core existe, verificar schema
		return c.setupSchema()
	}

	// Crear core
	createURL := fmt.Sprintf("http://%s:%s/solr/admin/cores?action=CREATE&name=%s&configSet=_default",
		getEnv("SOLR_HOST", "localhost"),
		getEnv("SOLR_PORT", "8983"),
		c.core)

	resp, err = c.client.Get(createURL)
	if err != nil {
		return fmt.Errorf("error creando core: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("error creando core: %s", string(body))
	}

	log.Printf("Core '%s' creado exitosamente", c.core)
	return c.setupSchema()
}

// setupSchema configura el schema de SolR
func (c *Client) setupSchema() error {
	schema := map[string]interface{}{
		"add-field": []map[string]interface{}{
			{"name": "id", "type": "string", "indexed": true, "stored": true, "required": true},
			{"name": "name", "type": "text_general", "indexed": true, "stored": true},
			{"name": "sport_type", "type": "string", "indexed": true, "stored": true},
			{"name": "location", "type": "text_general", "indexed": true, "stored": true},
			{"name": "address", "type": "text_general", "indexed": true, "stored": true},
			{"name": "price_per_hour", "type": "pdouble", "indexed": true, "stored": true},
			{"name": "description", "type": "text_general", "indexed": true, "stored": true},
			{"name": "image_url", "type": "string", "indexed": false, "stored": true},
			{"name": "is_available", "type": "boolean", "indexed": true, "stored": true},
			{"name": "owner_id", "type": "pint", "indexed": true, "stored": true},
			{"name": "created_at", "type": "pdate", "indexed": true, "stored": true},
			{"name": "updated_at", "type": "pdate", "indexed": true, "stored": true},
		},
	}

	url := fmt.Sprintf("%s/schema", c.baseURL)
	data, _ := json.Marshal(schema)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Ignorar errores de campos que ya existen
	if resp.StatusCode != 200 {
		log.Printf("Advertencia: Error configurando schema (puede que ya exista): %d", resp.StatusCode)
	}

	return nil
}

// IndexDocument indexa un documento en SolR
func (c *Client) IndexDocument(doc SolrDocument) error {
	updateURL := fmt.Sprintf("%s/update?commit=true", c.baseURL)

	update := map[string]interface{}{
		"add": []SolrDocument{doc},
	}

	data, err := json.Marshal(update)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", updateURL, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("error indexando documento: %s", string(body))
	}

	return nil
}

// DeleteDocument elimina un documento de SolR
func (c *Client) DeleteDocument(id string) error {
	updateURL := fmt.Sprintf("%s/update?commit=true", c.baseURL)

	update := map[string]interface{}{
		"delete": map[string]string{"id": id},
	}

	data, err := json.Marshal(update)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", updateURL, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("error eliminando documento: %s", string(body))
	}

	return nil
}

// Search busca documentos en SolR
func (c *Client) Search(query string, filters map[string]string, sort []string, page, limit int) (*SolrResponse, error) {
	searchURL := fmt.Sprintf("%s/select", c.baseURL)

	// Construir query
	q := query
	if q == "" {
		q = "*:*"
	}

	// Construir filtros
	fq := []string{}
	for key, value := range filters {
		if value != "" {
			fq = append(fq, fmt.Sprintf("%s:%s", key, value))
		}
	}

	// Construir sort
	sortStr := "created_at desc"
	if len(sort) > 0 {
		sortStr = ""
		for i, s := range sort {
			if i > 0 {
				sortStr += ","
			}
			sortStr += s
		}
	}

	// Construir URL con parámetros
	fqStr := joinStrings(fq, " AND ")

	params := fmt.Sprintf("?q=%s&sort=%s&start=%d&rows=%d&wt=json",
		q,
		sortStr,
		(page-1)*limit,
		limit)

	if fqStr != "" {
		params += "&fq=" + fqStr
	}

	req, err := http.NewRequest("GET", searchURL+params, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var solrResp SolrResponse
	if err := json.NewDecoder(resp.Body).Decode(&solrResp); err != nil {
		return nil, err
	}

	return &solrResp, nil
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
