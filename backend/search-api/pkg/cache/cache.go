package cache

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/patrickmn/go-cache"
)

type CacheManager struct {
	local          *cache.Cache
	distributed    *memcache.Client
	useLocal       bool
	useDistributed bool
}

// NewCacheManager crea un nuevo gestor de caché
func NewCacheManager() *CacheManager {
	cm := &CacheManager{
		useLocal:       true,
		useDistributed: true,
	}

	// Inicializar caché local (go-cache)
	cm.local = cache.New(5*time.Minute, 10*time.Minute) // Default TTL 5 min, cleanup 10 min

	// Inicializar caché distribuida (Memcached)
	memcachedHost := getEnv("MEMCACHED_HOST", "localhost")
	memcachedPort := getEnv("MEMCACHED_PORT", "11211")
	cm.distributed = memcache.New(fmt.Sprintf("%s:%s", memcachedHost, memcachedPort))

	// Verificar conexión a Memcached (intentar operación simple)
	_, err := cm.distributed.Get("_ping_test")
	if err != nil && err != memcache.ErrCacheMiss {
		log.Printf("Advertencia: No se pudo conectar a Memcached: %v. Usando solo caché local.", err)
		cm.useDistributed = false
	}

	return cm
}

// Get obtiene un valor de la caché (primero local, luego distribuida)
func (cm *CacheManager) Get(key string) ([]byte, error) {
	// Intentar obtener de caché local primero
	if cm.useLocal {
		if value, found := cm.local.Get(key); found {
			if str, ok := value.(string); ok {
				return []byte(str), nil
			}
			if bytes, ok := value.([]byte); ok {
				return bytes, nil
			}
		}
	}

	// Intentar obtener de caché distribuida
	if cm.useDistributed {
		item, err := cm.distributed.Get(key)
		if err == nil {
			// Almacenar en caché local para acceso futuro
			if cm.useLocal {
				cm.local.Set(key, item.Value, 5*time.Minute)
			}
			return item.Value, nil
		}
	}

	return nil, fmt.Errorf("key not found: %s", key)
}

// Set almacena un valor en ambas cachés
func (cm *CacheManager) Set(key string, value []byte, ttl time.Duration) error {
	// Almacenar en caché local
	if cm.useLocal {
		cm.local.Set(key, value, ttl)
	}

	// Almacenar en caché distribuida
	if cm.useDistributed {
		item := &memcache.Item{
			Key:        key,
			Value:      value,
			Expiration: int32(ttl.Seconds()),
		}
		if err := cm.distributed.Set(item); err != nil {
			log.Printf("Error almacenando en Memcached: %v", err)
			// No retornar error, continuar con caché local
		}
	}

	return nil
}

// SetJSON almacena un objeto JSON en la caché
func (cm *CacheManager) SetJSON(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return cm.Set(key, data, ttl)
}

// GetJSON obtiene un objeto JSON de la caché
func (cm *CacheManager) GetJSON(key string, dest interface{}) error {
	data, err := cm.Get(key)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Delete elimina una clave de ambas cachés
func (cm *CacheManager) Delete(key string) error {
	if cm.useLocal {
		cm.local.Delete(key)
	}
	if cm.useDistributed {
		return cm.distributed.Delete(key)
	}
	return nil
}

// GenerateKey genera una clave de caché basada en los parámetros de búsqueda
func (cm *CacheManager) GenerateKey(prefix string, params map[string]interface{}) string {
	// Crear una clave única basada en los parámetros
	key := prefix
	data, _ := json.Marshal(params)
	key += "_" + string(data)
	return key
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
