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
	sentStore  port.SentStore
}

func NewDailyReport(fetcher port.ArticleFetcher, summarizer port.Summarizer, notifier port.Notifier, sentStore port.SentStore) *DailyReport {
	return &DailyReport{
		fetcher:    fetcher,
		summarizer: summarizer,
		notifier:   notifier,
		sentStore:  sentStore,
	}
}

const maxPages = 5

func (d *DailyReport) Execute(ctx context.Context, articleLimit int) error {
	sentIDs, err := d.sentStore.LoadSentIDs()
	if err != nil {
		slog.Warn("failed to load sent IDs, proceeding without dedup", "error", err)
		sentIDs = make(map[string]bool)
	}

	newArticles := make([]model.Article, 0, articleLimit)
	for page := 1; page <= maxPages; page++ {
		slog.Info("fetching popular articles", "page", page, "perPage", articleLimit)
		articles, err := d.fetcher.FetchPopularArticles(ctx, page, articleLimit)
		if err != nil {
			return fmt.Errorf("failed to fetch articles (page %d): %w", page, err)
		}

		if len(articles) == 0 {
			slog.Info("no more articles available", "page", page)
			break
		}

		for _, a := range articles {
			if sentIDs[a.ID] {
				slog.Info("skipping already sent article", "title", a.Title)
				continue
			}
			newArticles = append(newArticles, a)
			if len(newArticles) >= articleLimit {
				break
			}
		}

		if len(newArticles) >= articleLimit {
			break
		}
	}

	if len(newArticles) == 0 {
		slog.Info("no new articles found, skipping")
		return nil
	}

	slog.Info("summarizing articles", "count", len(newArticles))
	summaries := make([]model.Summary, 0, len(newArticles))
	for _, article := range newArticles {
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

	newIDs := make([]string, 0, len(summaries))
	for _, s := range summaries {
		newIDs = append(newIDs, s.Article.ID)
	}
	if err := d.sentStore.SaveSentIDs(newIDs); err != nil {
		slog.Warn("failed to save sent IDs", "error", err)
	}

	slog.Info("daily report completed successfully")
	return nil
}
