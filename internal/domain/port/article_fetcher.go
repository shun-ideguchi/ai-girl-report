package port

import (
	"context"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
)

type ArticleFetcher interface {
	FetchPopularArticles(ctx context.Context, limit int) ([]model.Article, error)
}
