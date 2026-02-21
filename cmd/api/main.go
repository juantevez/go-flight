package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"travel-aggregator/internal/adapters/secondary/airlines"
	"travel-aggregator/internal/domain/model"
	"travel-aggregator/internal/domain/ports"
	"travel-aggregator/internal/domain/service"
)

// --- Implementación rápida del Cache para que el código compile ---
type MemoryCache struct {
	data sync.Map
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{}
}

func (m *MemoryCache) Get(ctx context.Context, key string) ([]model.Flight, bool) {
	val, ok := m.data.Load(key)
	if !ok {
		return nil, false
	}
	return val.([]model.Flight), true
}

func (m *MemoryCache) Set(ctx context.Context, key string, flights []model.Flight, ttl time.Duration) error {
	m.data.Store(key, flights)
	// En una implementación real, aquí usarías un timer para el TTL
	return nil
}

// --- Fin de la implementación del Cache ---

func main() {
	log.Println("🔧 Inicializando configuración...")

	// 1. Configuramos proveedores (Mocks)
	iberia := &airlines.MockAirline{Name: "Iberia", Delay: 500 * time.Millisecond}
	latam := &airlines.MockAirline{Name: "Latam", Delay: 4 * time.Second}

	providers := []ports.AirlineProvider{iberia, latam}

	// 2. Instanciamos el Caché (Resolviendo el error de "unknown type")
	flightCache := NewMemoryCache()

	// 3. Creamos el servicio con AMBOS argumentos (Resolviendo "not enough arguments")
	searchService := service.NewSearchService(providers, flightCache)

	// 4. Definimos el Handler HTTP
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📥 Petición recibida: %s", r.URL.String())

		// Contexto con timeout de 2 segundos para la búsqueda
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		criteria := model.SearchCriteria{
			Origin:      r.URL.Query().Get("from"),
			Destination: r.URL.Query().Get("to"),
		}

		// Ejecutamos la búsqueda (que ahora internamente usa el caché)
		results := searchService.Search(ctx, criteria)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	// 5. Servidor
	port := ":8080"
	log.Printf("🚀 Servidor escuchando en http://localhost%s/search", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("🚨 ERROR CRÍTICO: No se pudo iniciar el servidor: %v", err)
	}
}
