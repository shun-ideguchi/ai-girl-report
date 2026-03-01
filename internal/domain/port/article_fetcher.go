package port

import (
	"context"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
)

type ArticleFetcher interface {
	FetchPopularArticles(ctx context.Context, page, perPage int) ([]model.Article, error)
}
