package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
	"travel-aggregator/internal/domain/model"
	"travel-aggregator/internal/domain/ports"
)

type SearchService struct {
	providers []ports.AirlineProvider
	cache     ports.FlightCache // Puerto de salida para el caché
}

func NewSearchService(p []ports.AirlineProvider, c ports.FlightCache) *SearchService {
	return &SearchService{
		providers: p,
		cache:     c,
	}
}

func (s *SearchService) Search(ctx context.Context, criteria model.SearchCriteria) []model.Flight {
	// 1. Generar una clave única para la búsqueda (Origen + Destino)
	cacheKey := fmt.Sprintf("search:%s:%s", criteria.Origin, criteria.Destination)

	// 2. INTENTAR OBTENER DEL CACHÉ (Fast Path)
	if cachedResults, found := s.cache.Get(ctx, cacheKey); found {
		log.Printf("🎯 Cache Hit para %s", cacheKey)
		return cachedResults
	}

	log.Printf("🌐 Cache Miss para %s. Consultando proveedores...", cacheKey)

	// 3. EJECUTAR BÚSQUEDA CONCURRENTE (Slow Path)
	results := s.runConcurrentSearch(ctx, criteria)

	// 4. GUARDAR EN EL CACHÉ (Background)
	// Guardamos los resultados por 5 minutos si encontramos algo
	if len(results) > 0 {
		go func() {
			err := s.cache.Set(context.Background(), cacheKey, results, 5*time.Minute)
			if err != nil {
				log.Printf("⚠️ Error guardando en cache: %v", err)
			}
		}()
	}

	return results
}

// Lógica de Fan-out que ya teníamos optimizada
func (s *SearchService) runConcurrentSearch(ctx context.Context, criteria model.SearchCriteria) []model.Flight {
	resultsChan := make(chan []model.Flight, len(s.providers))
	var wg sync.WaitGroup

	for _, provider := range s.providers {
		wg.Add(1)
		go func(p ports.AirlineProvider) {
			defer wg.Done()

			// Cada provider respeta el context (timeout de 2s)
			flights, err := p.GetFlights(ctx, criteria)
			if err != nil {
				log.Printf("❌ Error en %s: %v", p.GetName(), err)
				return
			}
			resultsChan <- flights
		}(provider)
	}

	// Cerrar el canal cuando todos terminen o el contexto expire
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var allFlights []model.Flight
	for flights := range resultsChan {
		allFlights = append(allFlights, flights...)
	}

	return allFlights
}
