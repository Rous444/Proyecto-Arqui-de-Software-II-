package tests

import (
	"testing"

	"search-api/internal/domain"
	"search-api/internal/repository"
	"search-api/internal/service"
	"search-api/pkg/cache"
)

// mockCourtRepository reemplaza a Solr: devuelve resultados fijos y guarda la
// última request para verificar qué le pasó el service.
type mockCourtRepository struct {
	total   int
	lastReq *domain.SearchRequest
}

func (m *mockCourtRepository) Search(req *domain.SearchRequest) ([]*domain.Court, int, error) {
	m.lastReq = req
	return []*domain.Court{{ID: 1, Name: "Cancha Central"}}, m.total, nil
}

func (m *mockCourtRepository) GetByID(id int) (*domain.Court, error) { return nil, nil }
func (m *mockCourtRepository) GetBySportType(string) ([]*domain.Court, error) {
	return []*domain.Court{}, nil
}
func (m *mockCourtRepository) GetByLocation(string) ([]*domain.Court, error) {
	return []*domain.Court{}, nil
}

func TestSearchCourts_ValoresPorDefecto(t *testing.T) {
	repo := &mockCourtRepository{}
	svc := service.NewSearchService(repo, cache.NewCacheManager())

	if _, err := svc.SearchCourts(&domain.SearchRequest{}); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if repo.lastReq.Page != 1 || repo.lastReq.Limit != 10 {
		t.Errorf("se esperaba page 1 y limit 10, obtuvo %d y %d", repo.lastReq.Page, repo.lastReq.Limit)
	}
}

func TestSearchCourts_CalculaTotalDePaginas(t *testing.T) {
	repo := &mockCourtRepository{total: 25}
	svc := service.NewSearchService(repo, cache.NewCacheManager())

	resp, err := svc.SearchCourts(&domain.SearchRequest{SearchQuery: "paginas", Limit: 10})
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if resp.Total != 25 || resp.TotalPages != 3 {
		t.Errorf("25 resultados de a 10 son 3 páginas, obtuvo total %d y %d páginas", resp.Total, resp.TotalPages)
	}
}

func TestSearchCourts_DeporteInvalido(t *testing.T) {
	svc := service.NewSearchService(&mockCourtRepository{}, cache.NewCacheManager())

	if _, err := svc.SearchCourts(&domain.SearchRequest{SportType: "basket"}); err == nil {
		t.Fatal("se esperaba error para un deporte inválido")
	}
}

func TestSearchCourts_OrdenInvalido(t *testing.T) {
	svc := service.NewSearchService(&mockCourtRepository{}, cache.NewCacheManager())

	if _, err := svc.SearchCourts(&domain.SearchRequest{Sort: []string{"password asc"}}); err == nil {
		t.Fatal("se esperaba error para un campo de orden inválido")
	}
}

func TestBuildQuery_ArmaLaConsultaDeSolr(t *testing.T) {
	// Sin acentos, separando letras de números y con cada palabra como prefijo.
	got := repository.BuildQuery(&domain.SearchRequest{SearchQuery: "Fútbol5 Córdoba"})
	want := "search_text:(futbol* AND 5* AND cordoba*)"
	if got != want {
		t.Errorf("esperaba %q, obtuvo %q", want, got)
	}

	// Los caracteres especiales de Solr no pueden romper la consulta.
	got = repository.BuildQuery(&domain.SearchRequest{SearchQuery: `name:*) OR (*:*`})
	want = "search_text:(name* AND or*)"
	if got != want {
		t.Errorf("esperaba %q, obtuvo %q", want, got)
	}

	if got := repository.BuildQuery(&domain.SearchRequest{}); got != "*:*" {
		t.Errorf("sin texto debe buscar todo (*:*), obtuvo %q", got)
	}
}
