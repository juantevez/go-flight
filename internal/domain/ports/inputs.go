package ports

import (
	"context"
	"travel-aggregator/internal/domain/model"
)

// SearchUseCase define el puerto de entrada para las búsquedas de vuelos.
// Es lo que el adaptador primario (REST) llamará.
type SearchUseCase interface {
	Search(ctx context.Context, criteria model.SearchCriteria) []model.Flight
}
