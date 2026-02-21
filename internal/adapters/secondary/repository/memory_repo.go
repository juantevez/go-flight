package repository

import (
	"context"
	"fmt"
	"travel-aggregator/internal/domain/model"
)

type MemoryRepo struct{}

func (r *MemoryRepo) SaveSearch(ctx context.Context, c model.SearchCriteria, count int) error {
	fmt.Printf("[DB LOG] Guardada búsqueda desde %s con %d resultados\n", c.Origin, count)
	return nil
}
