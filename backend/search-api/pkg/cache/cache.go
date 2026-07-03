package cache

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync/atomic"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/karlseguin/ccache"
)

type CacheManager struct {
	local          *ccache.Cache
	distributed    *memcache.Client
	useLocal       bool
	useDistributed bool
	version        int64
}

// NewCacheManager crea un gestor de cache con doble capa:
// CCache local en memoria y Memcached distribuido.
func NewCacheManager() *CacheManager {
	cm := &CacheManager{
		useLocal:       true,
		useDistributed: true,
	}

	cm.local = ccache.New(ccache.Configure().MaxSize(10000).ItemsToPrune(500))

	memcachedHost := getEnv("MEMCACHED_HOST", "localhost")
	memcachedPort := getEnv("MEMCACHED_PORT", "11211")
	cm.distributed = memcache.New(fmt.Sprintf("%s:%s", memcachedHost, memcachedPort))

	_, err := cm.distributed.Get("_ping_test")
	if err != nil && err != memcache.ErrCacheMiss {
		log.Printf("Advertencia: No se pudo conectar a Memcached: %v. Usando solo cache local.", err)
		cm.useDistributed = false
	}

	return cm
}

// Get obtiene un valor de cache, primero desde CCache y luego desde Memcached.
func (cm *CacheManager) Get(key string) ([]byte, error) {
	cacheKey := cm.versionedKey(key)

	if cm.useLocal {
		if item := cm.local.Get(cacheKey); item != nil && !item.Expired() {
			if bytes, ok := item.Value().([]byte); ok {
				return bytes, nil
			}
		}
	}

	if cm.useDistributed {
		item, err := cm.distributed.Get(cacheKey)
		if err == nil {
			if cm.useLocal {
				cm.local.Set(cacheKey, item.Value, 5*time.Minute)
			}
			return item.Value, nil
		}
	}

	return nil, fmt.Errorf("key not found: %s", key)
}

// Set almacena un valor en CCache y Memcached.
func (cm *CacheManager) Set(key string, value []byte, ttl time.Duration) error {
	cacheKey := cm.versionedKey(key)

	if cm.useLocal {
		cm.local.Set(cacheKey, value, ttl)
	}

	if cm.useDistributed {
		item := &memcache.Item{
			Key:        cacheKey,
			Value:      value,
			Expiration: int32(ttl.Seconds()),
		}
		if err := cm.distributed.Set(item); err != nil {
			log.Printf("Error almacenando en Memcached: %v", err)
		}
	}

	return nil
}

// SetJSON serializa y almacena un objeto JSON en ambas capas de cache.
func (cm *CacheManager) SetJSON(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return cm.Set(key, data, ttl)
}

// GetJSON obtiene un objeto JSON desde cache.
func (cm *CacheManager) GetJSON(key string, dest interface{}) error {
	data, err := cm.Get(key)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Delete elimina una clave de ambas capas de cache.
func (cm *CacheManager) Delete(key string) error {
	cacheKey := cm.versionedKey(key)

	if cm.useLocal {
		cm.local.Delete(cacheKey)
	}
	if cm.useDistributed {
		return cm.distributed.Delete(cacheKey)
	}
	return nil
}

// InvalidateAll invalida todas las claves lógicas de cache.
func (cm *CacheManager) InvalidateAll() {
	atomic.AddInt64(&cm.version, 1)
	if cm.useDistributed {
		if err := cm.distributed.FlushAll(); err != nil {
			log.Printf("Advertencia: no se pudo limpiar Memcached: %v", err)
		}
	}
}

// GenerateKey genera una clave estable basada en los parametros de busqueda.
func (cm *CacheManager) GenerateKey(prefix string, params map[string]interface{}) string {
	data, _ := json.Marshal(params)
	return prefix + "_" + string(data)
}

func (cm *CacheManager) versionedKey(key string) string {
	return fmt.Sprintf("v%d:%s", atomic.LoadInt64(&cm.version), key)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
