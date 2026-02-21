package ports

import (
	"context"
	"travel-aggregator/internal/domain/model"
)

type SearchLogRepository interface {
	SaveSearch(ctx context.Context, criteria model.SearchCriteria, resultsCount int) error
}
