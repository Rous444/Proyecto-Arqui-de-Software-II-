package repository

import (
	"fmt"
	"search-api/internal/domain"
	"search-api/pkg/solr"
	"strconv"
)

type searchRepository struct {
	solrClient *solr.Client
}

// NewSearchRepository crea una nueva instancia del repositorio de búsqueda
func NewSearchRepository(solrClient *solr.Client) domain.CourtRepository {
	return &searchRepository{
		solrClient: solrClient,
	}
}

// Search busca canchas en SolR según los filtros proporcionados
func (r *searchRepository) Search(filters *domain.SearchRequest) ([]*domain.Court, error) {
	// Construir query de SolR
	query := "*:*"
	if filters.SearchQuery != "" {
		query = fmt.Sprintf("(name:*%s* OR description:*%s*)", filters.SearchQuery, filters.SearchQuery)
	}

	// Construir filtros
	solrFilters := make(map[string]string)
	if filters.SportType != "" {
		solrFilters["sport_type"] = filters.SportType
	}
	if filters.Location != "" {
		solrFilters["location"] = fmt.Sprintf("*%s*", filters.Location)
	}
	// Manejar rango de precios
	if filters.MinPrice != nil && filters.MaxPrice != nil {
		solrFilters["price_per_hour"] = fmt.Sprintf("[%f TO %f]", *filters.MinPrice, *filters.MaxPrice)
	} else if filters.MinPrice != nil {
		solrFilters["price_per_hour"] = fmt.Sprintf("[%f TO *]", *filters.MinPrice)
	} else if filters.MaxPrice != nil {
		solrFilters["price_per_hour"] = fmt.Sprintf("[* TO %f]", *filters.MaxPrice)
	}
	if filters.IsAvailable != nil {
		solrFilters["is_available"] = strconv.FormatBool(*filters.IsAvailable)
	}

	// Construir ordenamiento
	sort := []string{"id asc"} // Por defecto
	if len(filters.Sort) > 0 {
		sort = filters.Sort
	}

	// Paginación
	page := filters.Page
	if page <= 0 {
		page = 1
	}
	limit := filters.Limit
	if limit <= 0 {
		limit = 10
	}

	// Buscar en SolR
	solrResp, err := r.solrClient.Search(query, solrFilters, sort, page, limit)
	if err != nil {
		return nil, err
	}

	// Convertir documentos de SolR a Court
	courts := make([]*domain.Court, 0, len(solrResp.Response.Docs))
	for _, rawDoc := range solrResp.Response.Docs {
		doc := rawDoc.ToSolrDocument()
		id, _ := strconv.Atoi(doc.ID)
		court := &domain.Court{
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
		courts = append(courts, court)
	}

	return courts, nil
}

// Count cuenta el total de canchas que coinciden con los filtros
func (r *searchRepository) Count(filters *domain.SearchRequest) (int, error) {
	query := "*:*"
	if filters.SearchQuery != "" {
		query = fmt.Sprintf("(name:*%s* OR description:*%s*)", filters.SearchQuery, filters.SearchQuery)
	}

	solrFilters := make(map[string]string)
	if filters.SportType != "" {
		solrFilters["sport_type"] = filters.SportType
	}
	if filters.Location != "" {
		solrFilters["location"] = fmt.Sprintf("*%s*", filters.Location)
	}
	// Manejar rango de precios
	if filters.MinPrice != nil && filters.MaxPrice != nil {
		solrFilters["price_per_hour"] = fmt.Sprintf("[%f TO %f]", *filters.MinPrice, *filters.MaxPrice)
	} else if filters.MinPrice != nil {
		solrFilters["price_per_hour"] = fmt.Sprintf("[%f TO *]", *filters.MinPrice)
	} else if filters.MaxPrice != nil {
		solrFilters["price_per_hour"] = fmt.Sprintf("[* TO %f]", *filters.MaxPrice)
	}
	if filters.IsAvailable != nil {
		solrFilters["is_available"] = strconv.FormatBool(*filters.IsAvailable)
	}

	solrResp, err := r.solrClient.Search(query, solrFilters, []string{}, 1, 0)
	if err != nil {
		return 0, err
	}

	return solrResp.Response.NumFound, nil
}

// GetByID obtiene una cancha por su ID (desde SolR)
func (r *searchRepository) GetByID(id int) (*domain.Court, error) {
	filters := map[string]string{
		"id": fmt.Sprintf("%d", id),
	}

	solrResp, err := r.solrClient.Search(fmt.Sprintf("id:%d", id), filters, []string{}, 1, 1)
	if err != nil {
		return nil, err
	}

	if len(solrResp.Response.Docs) == 0 {
		return nil, nil
	}

	rawDoc := solrResp.Response.Docs[0]
	doc := rawDoc.ToSolrDocument()
	courtID, _ := strconv.Atoi(doc.ID)
	return &domain.Court{
		ID:           courtID,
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
	}, nil
}

// GetBySportType obtiene canchas por tipo de deporte
func (r *searchRepository) GetBySportType(sportType string) ([]*domain.Court, error) {
	filters := &domain.SearchRequest{
		SportType: sportType,
		Page:      1,
		Limit:     100,
	}
	return r.Search(filters)
}

// GetByLocation obtiene canchas por ubicación
func (r *searchRepository) GetByLocation(location string) ([]*domain.Court, error) {
	filters := &domain.SearchRequest{
		Location: location,
		Page:     1,
		Limit:    100,
	}
	return r.Search(filters)
}
