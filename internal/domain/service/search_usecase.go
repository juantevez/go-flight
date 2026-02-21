package service

import (
	"context"
	"sync"
	"travel-aggregator/internal/domain/model"
	"travel-aggregator/internal/domain/ports"
)

type SearchService struct {
	providers []ports.AirlineProvider
}

func NewSearchService(providers []ports.AirlineProvider) *SearchService {
	return &SearchService{providers: providers}
}

func (s *SearchService) Search(ctx context.Context, criteria model.SearchCriteria) []model.Flight {
	resultsChan := make(chan []model.Flight, len(s.providers))
	var wg sync.WaitGroup

	// FAN-OUT: Lanzamos una goroutine por cada proveedor
	for _, provider := range s.providers {
		wg.Add(1)
		go func(p ports.AirlineProvider) {
			defer wg.Done()

			// Llamada al proveedor (cada uno es un adaptador diferente)
			flights, err := p.GetFlights(ctx, criteria)
			if err != nil {
				// En un agregador, si una aerolínea falla, seguimos con las demás
				return
			}
			resultsChan <- flights
		}(provider)
	}

	// Cerramos el canal cuando todos terminen para que el Fan-In no se bloquee
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// FAN-IN: Recolectamos los resultados
	var allFlights []model.Flight
	for flights := range resultsChan {
		allFlights = append(allFlights, flights...)
	}

	return allFlights
}
