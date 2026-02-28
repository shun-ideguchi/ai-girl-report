package port

import (
	"context"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
)

type Notifier interface {
	Notify(ctx context.Context, summaries []model.Summary) error
}
