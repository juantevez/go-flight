package airlines

import (
	"context"
	"fmt"
	"time"
	"travel-aggregator/internal/domain/model"
)

type MockAirline struct {
	Name  string
	Delay time.Duration // Para simular latencia de red
}

func (m *MockAirline) GetName() string {
	return m.Name
}

func (m *MockAirline) GetFlights(ctx context.Context, criteria model.SearchCriteria) ([]model.Flight, error) {
	// SIMULACIÓN DE LATENCIA
	select {
	case <-time.After(m.Delay):
		// Si pasa el tiempo, devolvemos datos "fake"
		return []model.Flight{
			{
				ID:          fmt.Sprintf("%s-123", m.Name),
				Airline:     m.Name,
				Origin:      criteria.Origin,
				Destination: criteria.Destination,
				Price:       450.0,
			},
		}, nil
	case <-ctx.Done():
		// Si el context se cancela por timeout ANTES de que pase el delay
		return nil, ctx.Err()
	}
}
