package solr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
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
	// Campos derivados, se calculan en IndexDocument: texto normalizado sin
	// acentos para buscar, y la ubicación normalizada para filtrar.
	SearchText   string `json:"search_text,omitempty"`
	LocationNorm string `json:"location_norm,omitempty"`
}

// multi acepta un valor suelto o un arreglo. Según cómo esté definido el campo
// en el schema (single o multiValued), Solr devuelve "x" o ["x"].
type multi[T any] []T

func (m *multi[T]) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if string(b) == "null" {
		*m = nil
		return nil
	}
	if len(b) > 0 && b[0] == '[' {
		var arr []T
		if err := json.Unmarshal(b, &arr); err != nil {
			return err
		}
		*m = arr
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*m = multi[T]{v}
	return nil
}

// SolrDocumentRaw representa un documento como viene de Solr
type SolrDocumentRaw struct {
	ID           string           `json:"id"`
	Name         multi[string]    `json:"name"`
	SportType    multi[string]    `json:"sport_type"`
	Location     multi[string]    `json:"location"`
	Address      multi[string]    `json:"address"`
	PricePerHour multi[float64]   `json:"price_per_hour"`
	Description  multi[string]    `json:"description"`
	ImageURL     multi[string]    `json:"image_url"`
	IsAvailable  multi[bool]      `json:"is_available"`
	OwnerID      multi[int]       `json:"owner_id"`
	CreatedAt    multi[time.Time] `json:"created_at"`
	UpdatedAt    multi[time.Time] `json:"updated_at"`
}

// ToSolrDocument convierte un SolrDocumentRaw a SolrDocument
func (raw *SolrDocumentRaw) ToSolrDocument() *SolrDocument {
	doc := &SolrDocument{
		ID: raw.ID,
	}

	if len(raw.Name) > 0 {
		doc.Name = raw.Name[0]
	}
	if len(raw.SportType) > 0 {
		doc.SportType = raw.SportType[0]
	}
	if len(raw.Location) > 0 {
		doc.Location = raw.Location[0]
	}
	if len(raw.Address) > 0 {
		doc.Address = raw.Address[0]
	}
	if len(raw.PricePerHour) > 0 {
		doc.PricePerHour = raw.PricePerHour[0]
	}
	if len(raw.Description) > 0 {
		doc.Description = raw.Description[0]
	}
	if len(raw.ImageURL) > 0 {
		doc.ImageURL = raw.ImageURL[0]
	}
	if len(raw.IsAvailable) > 0 {
		doc.IsAvailable = raw.IsAvailable[0]
	}
	if len(raw.OwnerID) > 0 {
		doc.OwnerID = raw.OwnerID[0]
	}
	if len(raw.CreatedAt) > 0 {
		doc.CreatedAt = raw.CreatedAt[0]
	}
	if len(raw.UpdatedAt) > 0 {
		doc.UpdatedAt = raw.UpdatedAt[0]
	}

	return doc
}

type SolrResponse struct {
	Response struct {
		NumFound int               `json:"numFound"`
		Start    int               `json:"start"`
		Docs     []SolrDocumentRaw `json:"docs"`
	} `json:"response"`
}

type SolrUpdateResponse struct {
	ResponseHeader struct {
		Status int `json:"status"`
	} `json:"responseHeader"`
}

// NewClient crea un nuevo cliente de SolR
func NewClient(host, port, core string) *Client {
	return &Client{
		baseURL: fmt.Sprintf("http://%s:%s/solr/%s", host, port, core),
		core:    core,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// NewClientFromURL crea un cliente apuntando a la URL completa de un core
// (por ejemplo http://localhost:8983/solr/courts). Se usa en los tests.
func NewClientFromURL(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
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

// schemaFields son los campos del índice. "id" no va porque ya viene en el
// configset _default. Los *_str son copias sin tokenizar para poder ordenar
// por texto; search_text y location_norm se usan para buscar sin acentos.
var schemaFields = []map[string]interface{}{
	{"name": "name", "type": "text_general", "multiValued": false, "indexed": true, "stored": true},
	{"name": "sport_type", "type": "string", "indexed": true, "stored": true},
	{"name": "location", "type": "text_general", "multiValued": false, "indexed": true, "stored": true},
	{"name": "address", "type": "text_general", "multiValued": false, "indexed": true, "stored": true},
	{"name": "price_per_hour", "type": "pdouble", "indexed": true, "stored": true},
	{"name": "description", "type": "text_general", "multiValued": false, "indexed": true, "stored": true},
	{"name": "image_url", "type": "string", "indexed": false, "stored": true},
	{"name": "is_available", "type": "boolean", "indexed": true, "stored": true},
	{"name": "owner_id", "type": "pint", "indexed": true, "stored": true},
	{"name": "created_at", "type": "pdate", "indexed": true, "stored": true},
	{"name": "updated_at", "type": "pdate", "indexed": true, "stored": true},
	{"name": "search_text", "type": "text_general", "multiValued": false, "indexed": true, "stored": false},
	{"name": "location_norm", "type": "text_general", "multiValued": false, "indexed": true, "stored": false},
	{"name": "name_str", "type": "string", "docValues": true, "indexed": true, "stored": false},
	{"name": "location_str", "type": "string", "docValues": true, "indexed": true, "stored": false},
	{"name": "sport_type_str", "type": "string", "docValues": true, "indexed": true, "stored": false},
}

var schemaCopyFields = [][2]string{
	{"name", "name_str"},
	{"location", "location_str"},
	{"sport_type", "sport_type_str"},
}

// setupSchema crea los campos que falten. Cada campo va en su propio comando:
// el Schema API aplica cada pedido entero o nada, así que mandarlos juntos hacía
// que un solo campo existente (como "id") cancelara todos los demás.
func (c *Client) setupSchema() error {
	created := map[string]bool{}
	for _, field := range schemaFields {
		ok, err := c.schemaCommand("add-field", field)
		if err != nil {
			return err
		}
		if ok {
			created[field["name"].(string)] = true
		}
	}
	// La copia solo se agrega si el destino lo creamos recién: si ya existía,
	// su copyField también existe y duplicarlo copiaría el valor dos veces.
	for _, cf := range schemaCopyFields {
		if !created[cf[1]] {
			continue
		}
		if _, err := c.schemaCommand("add-copy-field", map[string]string{"source": cf[0], "dest": cf[1]}); err != nil {
			return err
		}
	}
	log.Printf("Schema de SolR verificado: %d campos nuevos", len(created))
	return nil
}

// schemaCommand manda un comando al Schema API. Devuelve false (sin error) si
// Solr lo rechaza, por ejemplo porque el campo ya existe.
func (c *Client) schemaCommand(command string, body interface{}) (bool, error) {
	data, err := json.Marshal(map[string]interface{}{command: body})
	if err != nil {
		return false, err
	}
	resp, err := c.client.Post(c.baseURL+"/schema", "application/json", bytes.NewReader(data))
	if err != nil {
		return false, fmt.Errorf("error configurando schema: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == http.StatusOK, nil
}

// ConfigureSchema configura el schema de SolR (alias público de setupSchema)
func (c *Client) ConfigureSchema() error {
	return c.setupSchema()
}

// IndexDocument indexa un documento en SolR
func (c *Client) IndexDocument(doc SolrDocument) error {
	updateURL := fmt.Sprintf("%s/update?commit=true", c.baseURL)

	doc.SearchText = BuildSearchText(doc)
	doc.LocationNorm = strings.Join(Terms(doc.Location), " ")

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

// DeleteAllDocuments elimina todos los documentos del core de SolR
func (c *Client) DeleteAllDocuments() error {
	updateURL := fmt.Sprintf("%s/update?commit=true", c.baseURL)

	update := map[string]interface{}{
		"delete": map[string]string{"query": "*:*"},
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
		return fmt.Errorf("error eliminando documentos: %s", string(body))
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

// Search busca documentos en SolR. q es la consulta principal, fq los filtros
// (no afectan la relevancia y Solr los cachea por separado), sort los órdenes
// ("campo asc") y page/limit la paginación. En la misma respuesta viene numFound,
// el total de resultados, así que no hace falta una segunda consulta para contar.
func (c *Client) Search(q string, fq []string, sort []string, page, limit int) (*SolrResponse, error) {
	searchURL := fmt.Sprintf("%s/select", c.baseURL)

	if q == "" {
		q = "*:*"
	}
	if page <= 0 {
		page = 1
	}
	if limit < 0 {
		limit = 0
	}

	params := url.Values{}
	params.Set("q", q)
	params.Set("start", strconv.Itoa((page-1)*limit))
	params.Set("rows", strconv.Itoa(limit))
	params.Set("wt", "json")
	if len(sort) > 0 {
		params.Set("sort", strings.Join(sort, ","))
	}
	for _, f := range fq {
		if f != "" {
			params.Add("fq", f)
		}
	}

	finalURL := searchURL + "?" + params.Encode()

	req, err := http.NewRequest("GET", finalURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error realizando petición a Solr: %w", err)
	}
	defer resp.Body.Close()

	// Leer el cuerpo completo para poder mostrarlo en caso de error
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta de Solr: %w", err)
	}

	// Verificar código de estado
	if resp.StatusCode != 200 {
		log.Printf("Error en Solr (status %d): %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("Solr devolvió código %d: %s", resp.StatusCode, string(body[:min(200, len(body))]))
	}

	var solrResp SolrResponse
	if err := json.Unmarshal(body, &solrResp); err != nil {
		log.Printf("Error decodificando JSON de Solr. Respuesta: %s", string(body[:min(500, len(body))]))
		return nil, fmt.Errorf("error decodificando respuesta JSON de Solr: %w", err)
	}

	return &solrResp, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
