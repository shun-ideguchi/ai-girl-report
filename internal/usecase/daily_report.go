package usecase

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
	"github.com/shun-ideguchi/ai-girl-report/internal/domain/port"
)

type DailyReport struct {
	fetcher    port.ArticleFetcher
	summarizer port.Summarizer
	notifier   port.Notifier
}

func NewDailyReport(fetcher port.ArticleFetcher, summarizer port.Summarizer, notifier port.Notifier) *DailyReport {
	return &DailyReport{
		fetcher:    fetcher,
		summarizer: summarizer,
		notifier:   notifier,
	}
}

func (d *DailyReport) Execute(ctx context.Context, articleLimit int) error {
	slog.Info("fetching popular articles", "limit", articleLimit)
	articles, err := d.fetcher.FetchPopularArticles(ctx, articleLimit)
	if err != nil {
		return fmt.Errorf("failed to fetch articles: %w", err)
	}

	if len(articles) == 0 {
		slog.Info("no articles found, skipping")
		return nil
	}

	slog.Info("summarizing articles", "count", len(articles))
	summaries := make([]model.Summary, 0, len(articles))
	for _, article := range articles {
		summary, err := d.summarizer.Summarize(ctx, article)
		if err != nil {
			slog.Warn("failed to summarize article, skipping", "title", article.Title, "error", err)
			continue
		}
		summaries = append(summaries, summary)
	}

	if len(summaries) == 0 {
		slog.Warn("no summaries generated, skipping notification")
		return nil
	}

	slog.Info("sending notification", "summaries", len(summaries))
	if err := d.notifier.Notify(ctx, summaries); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	slog.Info("daily report completed successfully")
	return nil
}
