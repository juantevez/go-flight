package ports

import (
	"context"
	"travel-aggregator/internal/domain/model"
)

// AirlineProvider es el puerto de salida que cada adaptador de aerolínea debe implementar
type AirlineProvider interface {
	GetFlights(ctx context.Context, criteria model.SearchCriteria) ([]model.Flight, error)
	GetName() string
}

type SearchLogRepository interface {
	SaveSearch(ctx context.Context, criteria model.SearchCriteria, resultsCount int) error
}
