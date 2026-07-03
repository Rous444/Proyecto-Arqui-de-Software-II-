package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"search-api/internal/controllers"
	"search-api/internal/repository"
	"search-api/internal/service"
	"search-api/pkg/bookings"
	"search-api/pkg/cache"
	"search-api/pkg/middleware"
	"search-api/pkg/rabbitmq"
	"search-api/pkg/solr"
	"time"

	"github.com/gorilla/mux"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Leer configuración de SolR desde variables de entorno
	solrHost := getEnv("SOLR_HOST", "localhost")
	solrPort := getEnv("SOLR_PORT", "8983")
	solrCore := getEnv("SOLR_CORE", "courts")

	// Inicializar cliente SolR
	solrClient := solr.NewClient(solrHost, solrPort, solrCore)
	if err := solrClient.ConfigureSchema(); err != nil {
		log.Printf("Advertencia: Error configurando schema (puede que ya exista): %v", err)
	}

	// Inicializar caché
	cacheManager := cache.NewCacheManager()
	log.Println("Caché inicializada (CCache local + Memcached distribuida)")

	// Inicializar repositorio con SolR
	searchRepo := repository.NewSearchRepository(solrClient)

	// Inicializar servicio con caché
	searchService := service.NewSearchService(searchRepo, cacheManager)

	// Inicializar controlador
	searchController := controllers.NewSearchController(searchService)
	availabilityService := service.NewAvailabilityService()
	bookingsClient := bookings.NewClient()
	go syncCourtsFromBookings(bookingsClient, solrClient, cacheManager)

	// Inicializar consumidor RabbitMQ
	apiBaseURL := getEnv("API_BASE_URL", "http://localhost:3002") // API principal de canchas
	rabbitConsumer, err := rabbitmq.NewConsumer(solrClient, cacheManager)
	if err != nil {
		log.Printf("Advertencia: Error inicializando RabbitMQ: %v", err)
		log.Println("Continuando sin RabbitMQ...")
	} else {
		if err := rabbitConsumer.Start(apiBaseURL); err != nil {
			log.Printf("Advertencia: Error iniciando consumidor RabbitMQ: %v", err)
		} else {
			log.Println("Consumidor RabbitMQ iniciado")
		}
		defer rabbitConsumer.Close()
	}

	// Configurar rutas
	router := mux.NewRouter()

	// Aplicar CORS a todas las rutas
	router.Use(middleware.CORSMiddleware)

	apiRouter := router.PathPrefix("/api").Subrouter()
	searchRouter := apiRouter.PathPrefix("/search").Subrouter()

	// Soportar solicitudes al endpoint base /api/search (compatibilidad con frontend)
	apiRouter.HandleFunc("/search", searchController.SearchCourts).Methods("GET", "POST", "OPTIONS")
	apiRouter.HandleFunc("/search/", searchController.SearchCourts).Methods("GET", "POST", "OPTIONS")

	// Rutas de búsqueda
	searchRouter.HandleFunc("/courts", searchController.SearchCourts).Methods("GET", "POST", "OPTIONS")
	searchRouter.HandleFunc("/courts/{id}", searchController.GetCourt).Methods("GET", "OPTIONS")
	searchRouter.HandleFunc("/courts/{id}/action/availability", func(w http.ResponseWriter, r *http.Request) {
		getCourtAvailability(w, r, availabilityService)
	}).Methods("GET", "POST", "OPTIONS")
	searchRouter.HandleFunc("/courts/{id}/action/sync", func(w http.ResponseWriter, r *http.Request) {
		syncCourt(w, r, bookingsClient, solrClient, cacheManager)
	}).Methods("POST", "OPTIONS")
	searchRouter.HandleFunc("/courts/sport/{sportType}", searchController.GetCourtsBySportType).Methods("GET", "OPTIONS")

	// Ruta de salud
	router.HandleFunc("/health", healthCheck).Methods("GET")

	// Obtener puerto de variable de entorno o usar 3003 por defecto
	port := getEnv("PORT", "3003")

	log.Printf("Servidor iniciado en el puerto %s", port)
	log.Printf("Endpoints disponibles:")
	log.Printf("  GET/POST /api/search/courts - Buscar canchas (con SolR + caché)")
	log.Printf("  GET      /api/search/courts/{id} - Obtener cancha por ID")
	log.Printf("  GET      /api/search/courts/sport/{sportType} - Canchas por tipo de deporte")
	log.Printf("  GET      /health - Health check")
	log.Printf("\nCaracterísticas:")
	log.Printf("  - Motor de búsqueda: SolR")
	log.Printf("  - Caché: CCache (local) + Memcached (distribuida)")
	log.Printf("  - Sincronización: RabbitMQ consumer")
	log.Printf("  - Ordenamiento dinámico por múltiples campos")

	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), router); err != nil {
		log.Fatalf("Error iniciando el servidor: %v", err)
	}
}

// healthCheck maneja el endpoint de health check
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "search-api"})
}

// getCourtAvailability devuelve disponibilidad real consultando reservas en bookings-api
func getCourtAvailability(w http.ResponseWriter, r *http.Request, availSvc *service.AvailabilityService) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	courtID := vars["id"]
	if courtID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "id de cancha requerido"})
		return
	}

	var req service.AvailabilityRequest
	if r.Method == http.MethodPost {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "formato de solicitud inválido"})
			return
		}
	} else {
		req.FromDate = r.URL.Query().Get("from_date")
		req.ToDate = r.URL.Query().Get("to_date")
		if sm := r.URL.Query().Get("slot_minutes"); sm != "" {
			fmt.Sscanf(sm, "%d", &req.SlotMinutes)
		}
	}

	slots, err := availSvc.GetAvailability(courtID, req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"slots": slots})
}

func syncCourt(w http.ResponseWriter, r *http.Request, bookingsClient *bookings.Client, solrClient *solr.Client, cacheManager *cache.CacheManager) {
	w.Header().Set("Content-Type", "application/json")

	courtID := mux.Vars(r)["id"]
	if courtID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "id de cancha requerido"})
		return
	}

	court, err := bookingsClient.GetCourt(courtID)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if err := solrClient.IndexDocument(solr.SolrDocument{
		ID:           fmt.Sprintf("%d", court.ID),
		Name:         court.Name,
		SportType:    court.SportType,
		Location:     court.Location,
		Address:      court.Address,
		PricePerHour: court.PricePerHour,
		Description:  court.Description,
		ImageURL:     court.ImageURL,
		IsAvailable:  court.IsAvailable,
		OwnerID:      court.OwnerID,
		CreatedAt:    court.CreatedAt,
		UpdatedAt:    court.UpdatedAt,
	}); err != nil {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	cacheManager.InvalidateAll()
	json.NewEncoder(w).Encode(map[string]interface{}{"synced": true, "court_id": court.ID})
}

func syncCourtsFromBookings(bookingsClient *bookings.Client, solrClient *solr.Client, cacheManager *cache.CacheManager) {
	const maxAttempts = 10
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		courts, err := bookingsClient.ListCourts()
		if err != nil {
			log.Printf("Advertencia: no se pudieron sincronizar canchas desde bookings-api (intento %d/%d): %v", attempt, maxAttempts, err)
			time.Sleep(3 * time.Second)
			continue
		}

		if err := solrClient.DeleteAllDocuments(); err != nil {
			log.Printf("Advertencia: no se pudo limpiar índice SolR (intento %d/%d): %v", attempt, maxAttempts, err)
			time.Sleep(3 * time.Second)
			continue
		}

		for _, court := range courts {
			if err := solrClient.IndexDocument(solr.SolrDocument{
				ID:           fmt.Sprintf("%d", court.ID),
				Name:         court.Name,
				SportType:    court.SportType,
				Location:     court.Location,
				Address:      court.Address,
				PricePerHour: court.PricePerHour,
				Description:  court.Description,
				ImageURL:     court.ImageURL,
				IsAvailable:  court.IsAvailable,
				OwnerID:      court.OwnerID,
				CreatedAt:    court.CreatedAt,
				UpdatedAt:    court.UpdatedAt,
			}); err != nil {
				log.Printf("Advertencia: no se pudo indexar cancha %d: %v", court.ID, err)
			}
		}

		log.Printf("Sincronización inicial de canchas completada: %d canchas indexadas", len(courts))
		cacheManager.InvalidateAll()
		return
	}
	log.Printf("Advertencia: sincronización inicial de canchas agotó los reintentos")
}
