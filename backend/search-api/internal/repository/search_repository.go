package repository

import (
	"search-api/internal/domain"
	"search-api/pkg/solr"
	"strconv"
	"strings"
)

// SolrSearcher es lo que el repositorio necesita del cliente de Solr.
// Con una interfaz se puede reemplazar por un mock en los tests.
type SolrSearcher interface {
	Search(q string, fq []string, sort []string, page, limit int) (*solr.SolrResponse, error)
}

type searchRepository struct {
	solrClient SolrSearcher
}

// NewSearchRepository crea una nueva instancia del repositorio de búsqueda
func NewSearchRepository(solrClient SolrSearcher) domain.CourtRepository {
	return &searchRepository{
		solrClient: solrClient,
	}
}

// sortFields traduce los campos de orden de la API a campos de Solr. Los campos
// de texto se tokenizan (se parten en palabras) y no se pueden ordenar, así que
// se ordena por su copia sin tokenizar (*_str).
var sortFields = map[string]string{
	"name":           "name_str",
	"location":       "location_str",
	"sport_type":     "sport_type_str",
	"price_per_hour": "price_per_hour",
	"created_at":     "created_at",
	"updated_at":     "updated_at",
}

// BuildQuery arma la consulta principal (q). La búsqueda de texto va contra
// search_text, que tiene nombre, descripción, ubicación, dirección y deporte sin
// acentos. El texto del usuario se separa en palabras y se escapa, así que no
// puede romper ni alterar la consulta.
func BuildQuery(filters *domain.SearchRequest) string {
	if q := solr.PrefixQuery("search_text", filters.SearchQuery); q != "" {
		return q
	}
	return "*:*"
}

// BuildFilters arma los filtros (fq) a partir de la request.
func BuildFilters(filters *domain.SearchRequest) []string {
	var fq []string
	if filters.SportType != "" {
		fq = append(fq, "sport_type:"+solr.EscapeTerm(strings.ToLower(filters.SportType)))
	}
	if filters.Location != "" {
		if q := solr.PrefixQuery("location_norm", filters.Location); q != "" {
			fq = append(fq, q)
		}
	}
	if filters.MinPrice != nil || filters.MaxPrice != nil {
		fq = append(fq, "price_per_hour:["+formatBound(filters.MinPrice)+" TO "+formatBound(filters.MaxPrice)+"]")
	}
	if filters.IsAvailable != nil {
		fq = append(fq, "is_available:"+strconv.FormatBool(*filters.IsAvailable))
	}
	return fq
}

// BuildSort traduce el orden pedido a Solr. Sin orden explícito, si hay texto
// buscado se ordena por relevancia (score). Siempre se agrega "id asc" al final
// como desempate, para que la paginación sea estable entre páginas.
func BuildSort(filters *domain.SearchRequest) []string {
	var sort []string
	for _, s := range filters.Sort {
		parts := strings.Fields(s)
		if len(parts) != 2 {
			continue
		}
		field, ok := sortFields[parts[0]]
		if !ok {
			continue
		}
		sort = append(sort, field+" "+strings.ToLower(parts[1]))
	}
	if len(sort) == 0 && len(solr.Terms(filters.SearchQuery)) > 0 {
		sort = append(sort, "score desc")
	}
	return append(sort, "id asc")
}

func formatBound(v *float64) string {
	if v == nil {
		return "*"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

// Search busca canchas en SolR con una sola consulta: los resultados de la
// página pedida y el total (numFound) vienen en la misma respuesta.
func (r *searchRepository) Search(filters *domain.SearchRequest) ([]*domain.Court, int, error) {
	page := filters.Page
	if page <= 0 {
		page = 1
	}
	limit := filters.Limit
	if limit <= 0 {
		limit = 10
	}

	solrResp, err := r.solrClient.Search(BuildQuery(filters), BuildFilters(filters), BuildSort(filters), page, limit)
	if err != nil {
		return nil, 0, err
	}

	courts := make([]*domain.Court, 0, len(solrResp.Response.Docs))
	for i := range solrResp.Response.Docs {
		courts = append(courts, toCourt(solrResp.Response.Docs[i].ToSolrDocument()))
	}

	return courts, solrResp.Response.NumFound, nil
}

// GetByID obtiene una cancha por su ID (desde SolR)
func (r *searchRepository) GetByID(id int) (*domain.Court, error) {
	solrResp, err := r.solrClient.Search("id:"+solr.EscapeTerm(strconv.Itoa(id)), nil, nil, 1, 1)
	if err != nil {
		return nil, err
	}

	if len(solrResp.Response.Docs) == 0 {
		return nil, nil
	}

	return toCourt(solrResp.Response.Docs[0].ToSolrDocument()), nil
}

// GetBySportType obtiene canchas por tipo de deporte
func (r *searchRepository) GetBySportType(sportType string) ([]*domain.Court, error) {
	courts, _, err := r.Search(&domain.SearchRequest{SportType: sportType, Page: 1, Limit: 100})
	return courts, err
}

// GetByLocation obtiene canchas por ubicación
func (r *searchRepository) GetByLocation(location string) ([]*domain.Court, error) {
	courts, _, err := r.Search(&domain.SearchRequest{Location: location, Page: 1, Limit: 100})
	return courts, err
}

func toCourt(doc *solr.SolrDocument) *domain.Court {
	id, _ := strconv.Atoi(doc.ID)
	return &domain.Court{
		ID:           id,
		Name:         doc.Name,
		SportType:    doc.SportType,
		Location:     doc.Location,
		Address:      doc.Address,
		PricePerHour: doc.PricePerHour,
		Description:  doc.Description,
		ImageURL:     doc.ImageURL,
		IsAvailable:  doc.IsAvailable,
		OwnerID:      doc.OwnerID,
		CreatedAt:    doc.CreatedAt,
		UpdatedAt:    doc.UpdatedAt,
	}
}
