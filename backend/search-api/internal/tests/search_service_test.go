package tests

import (
	"search-api/internal/domain"
	"search-api/internal/service"
	"search-api/pkg/cache"
	"testing"
)

type mockCourtRepository struct {
	searchCalled bool
}

func (m *mockCourtRepository) Search(req *domain.SearchRequest) ([]*domain.Court, error) {
	m.searchCalled = true
	return []*domain.Court{}, nil
}

func (m *mockCourtRepository) GetByID(id int) (*domain.Court, error) {
	return nil, nil
}

func (m *mockCourtRepository) GetBySportType(sportType string) ([]*domain.Court, error) {
	return []*domain.Court{}, nil
}

func (m *mockCourtRepository) GetByLocation(location string) ([]*domain.Court, error) {
	return []*domain.Court{}, nil
}

func (m *mockCourtRepository) Count(req *domain.SearchRequest) (int, error) {
	return 0, nil
}

func TestSearchRequestDefaults(t *testing.T) {
	repo := &mockCourtRepository{}
	cacheManager := cache.NewCacheManager()
	searchService := service.NewSearchService(repo, cacheManager)

	req := &domain.SearchRequest{}
	_, err := searchService.SearchCourts(req)
	if err != nil {
		t.Fatalf("SearchCourts no debe devolver error con parámetros vacíos: %v", err)
	}

	if req.Page != 1 {
		t.Errorf("Page por defecto debe ser 1, obtuvo %d", req.Page)
	}

	if req.Limit != 10 {
		t.Errorf("Limit por defecto debe ser 10, obtuvo %d", req.Limit)
	}

	if !repo.searchCalled {
		t.Error("Se esperaba que Search fuese invocado en el repositorio")
	}
}

func TestSearchCourtsInvalidSport(t *testing.T) {
	repo := &mockCourtRepository{}
	cacheManager := cache.NewCacheManager()
	searchService := service.NewSearchService(repo, cacheManager)

	req := &domain.SearchRequest{SportType: "basket"}
	_, err := searchService.SearchCourts(req)
	if err == nil {
		t.Fatal("Se esperaba error para sport_type inválido")
	}
}

func TestCourtStruct(t *testing.T) {
	court := &domain.Court{
		ID:           1,
		Name:         "Canchita Centro",
		SportType:    "football",
		Location:     "Córdoba",
		PricePerHour: 4500,
		IsAvailable:  true,
	}

	if court.ID <= 0 {
		t.Error("ID debe ser mayor a 0")
	}

	if court.Name == "" {
		t.Error("Name no puede estar vacío")
	}

	if court.SportType == "" {
		t.Error("SportType no puede estar vacío")
	}

	if court.PricePerHour < 0 {
		t.Error("PricePerHour no puede ser negativo")
	}
}
