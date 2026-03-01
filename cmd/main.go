package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/port"
	"github.com/shun-ideguchi/ai-girl-report/internal/infrastructure/cache"
	"github.com/shun-ideguchi/ai-girl-report/internal/infrastructure/line"
	aisummarizer "github.com/shun-ideguchi/ai-girl-report/internal/infrastructure/openai"
	"github.com/shun-ideguchi/ai-girl-report/internal/infrastructure/qiita"
	"github.com/shun-ideguchi/ai-girl-report/internal/usecase"
)

type config struct {
	LLMProvider      string
	OpenAIAPIKey     string
	OpenAIModel      string
	QiitaAPIToken    string
	LineChannelToken string
	LineUserID       string
	ArticleLimit     int
	CachePath        string
}

func loadConfig() (config, error) {
	limit, err := strconv.Atoi(getEnv("ARTICLE_LIMIT", "5"))
	if err != nil {
		return config{}, fmt.Errorf("invalid ARTICLE_LIMIT: %w", err)
	}

	return config{
		LLMProvider:      getEnv("LLM_PROVIDER", "openai"),
		OpenAIAPIKey:     os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:      getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		QiitaAPIToken:    os.Getenv("QIITA_API_TOKEN"),
		LineChannelToken: os.Getenv("LINE_CHANNEL_TOKEN"),
		LineUserID:       os.Getenv("LINE_USER_ID"),
		ArticleLimit:     limit,
		CachePath:        getEnv("CACHE_PATH", ".cache/sent_articles.json"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	// .env があれば読み込む（なければスキップ）
	if err := godotenv.Load(); err != nil {
		slog.Info("no .env file found, using environment variables")
	}

	cfg, err := loadConfig()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	summarizer, err := newSummarizer(cfg)
	if err != nil {
		slog.Error("failed to create summarizer", "error", err)
		os.Exit(1)
	}

	fetcher := qiita.NewClient(cfg.QiitaAPIToken)
	notifier := line.NewNotifier(cfg.LineChannelToken, cfg.LineUserID)
	sentStore := cache.NewFileSentStore(cfg.CachePath)

	report := usecase.NewDailyReport(fetcher, summarizer, notifier, sentStore)

	ctx := context.Background()
	if err := report.Execute(ctx, cfg.ArticleLimit); err != nil {
		slog.Error("failed to execute daily report", "error", err)
		os.Exit(1)
	}
}

func newSummarizer(cfg config) (port.Summarizer, error) {
	switch cfg.LLMProvider {
	case "openai":
		if cfg.OpenAIAPIKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY is required when LLM_PROVIDER is openai")
		}
		return aisummarizer.NewSummarizer(cfg.OpenAIAPIKey, cfg.OpenAIModel), nil
	default:
		return nil, fmt.Errorf("unsupported LLM provider: %s", cfg.LLMProvider)
	}
}
