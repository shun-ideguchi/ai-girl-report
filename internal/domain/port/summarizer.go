package port

import (
	"context"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
)

type Summarizer interface {
	Summarize(ctx context.Context, article model.Article) (model.Summary, error)
}
