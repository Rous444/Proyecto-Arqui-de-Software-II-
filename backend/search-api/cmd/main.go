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
	"search-api/pkg/cache"
	"search-api/pkg/middleware"
	"search-api/pkg/rabbitmq"
	"search-api/pkg/solr"

	"github.com/gorilla/mux"
)

func main() {
	// Inicializar cliente SolR
	solrClient := solr.NewClient()
	if err := solrClient.CreateCore(); err != nil {
		log.Printf("Advertencia: Error creando core de SolR: %v", err)
		log.Println("Continuando sin SolR...")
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

	// Inicializar consumidor RabbitMQ
	apiBaseURL := getEnv("API_BASE_URL", "http://localhost:3002") // API principal de canchas
	rabbitConsumer, err := rabbitmq.NewConsumer(solrClient)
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
	searchRouter.HandleFunc("/courts/sport/{sportType}", searchController.GetCourtsBySportType).Methods("GET", "OPTIONS")

	// Ruta de salud
	router.HandleFunc("/health", healthCheck).Methods("GET")

	// Obtener puerto de variable de entorno o usar 3003 por defecto
	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}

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

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
