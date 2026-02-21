package ports

import (
	"context"
	"time"
	"travel-aggregator/internal/domain/model"
)

// Asegúrate de que esta interfaz exista
type FlightCache interface {
	Get(ctx context.Context, key string) ([]model.Flight, bool)
	Set(ctx context.Context, key string, flights []model.Flight, ttl time.Duration) error
}

type AirlineProvider interface {
	GetFlights(ctx context.Context, criteria model.SearchCriteria) ([]model.Flight, error)
	GetName() string
}
