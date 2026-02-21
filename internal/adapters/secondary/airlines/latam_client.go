package airlines

import (
	"context"
	"time"
	"travel-aggregator/internal/domain/model"
)

// LatamData es el DTO específico de Latam (campos en inglés y formato distinto)
type LatamData struct {
	FlightID string  `json:"id"`
	USDPrice float64 `json:"price_usd"`
}

type LatamClient struct {
	// Aquí irían la URL, API Keys, etc.
}

func NewLatamClient() *LatamClient {
	return &LatamClient{}
}

func (c *LatamClient) GetName() string {
	return "Latam Airlines"
}

func (c *LatamClient) GetFlights(ctx context.Context, criteria model.SearchCriteria) ([]model.Flight, error) {
	// SIMULACIÓN DE LATENCIA EXCESIVA
	// Simulamos que Latam tarda 5 segundos en responder
	timer := time.NewTimer(5 * time.Second)

	select {
	case <-timer.C:
		// Si llega a terminar (que no pasará si el timeout es de 2s)
		return []model.Flight{
			{
				ID:          "LA-999",
				Airline:     "Latam",
				Origin:      criteria.Origin,
				Destination: criteria.Destination,
				Price:       950.0,
				Currency:    "USD",
			},
		}, nil

	case <-ctx.Done():
		// ESTA ES LA PARTE CLAVE:
		// Si el SearchUseCase o el Handler cancelan el contexto,
		// esta Goroutine libera los recursos inmediatamente.
		return nil, ctx.Err()
	}
}
