package qiita

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
)

const baseURL = "https://qiita.com/api/v2"

type itemResponse struct {
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	Body       string        `json:"body"`
	URL        string        `json:"url"`
	Tags       []tagResponse `json:"tags"`
	LikesCount int           `json:"likes_count"`
	CreatedAt  time.Time     `json:"created_at"`
}

type tagResponse struct {
	Name string `json:"name"`
}

type Client struct {
	httpClient *http.Client
	token      string
}

func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		token:      token,
	}
}

func (c *Client) FetchPopularArticles(ctx context.Context, page, perPage int) ([]model.Article, error) {
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	query := fmt.Sprintf("created:>=%s stocks:>3", yesterday)

	endpoint, err := url.Parse(baseURL + "/items")
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	params := url.Values{}
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("per_page", fmt.Sprintf("%d", perPage))
	params.Set("query", query)
	endpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch articles: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var items []itemResponse
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	articles := make([]model.Article, 0, len(items))
	for _, item := range items {
		tags := make([]model.Tag, 0, len(item.Tags))
		for _, t := range item.Tags {
			tags = append(tags, model.Tag{Name: t.Name})
		}
		articles = append(articles, model.Article{
			ID:         item.ID,
			Title:      item.Title,
			Body:       item.Body,
			URL:        item.URL,
			Tags:       tags,
			LikesCount: item.LikesCount,
			CreatedAt:  item.CreatedAt,
		})
	}

	return articles, nil
}
