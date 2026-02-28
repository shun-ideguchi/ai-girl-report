package line

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
)

const pushMessageURL = "https://api.line.me/v2/bot/message/push"

type pushMessageRequest struct {
	To       string    `json:"to"`
	Messages []message `json:"messages"`
}

type message struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Notifier struct {
	httpClient   *http.Client
	channelToken string
	userID       string
}

func NewNotifier(channelToken string, userID string) *Notifier {
	return &Notifier{
		httpClient:   &http.Client{Timeout: 30 * time.Second},
		channelToken: channelToken,
		userID:       userID,
	}
}

func (n *Notifier) Notify(ctx context.Context, summaries []model.Summary) error {
	text := buildMessage(summaries)

	// LINE Messaging API has a 5000 character limit per message
	messages := splitMessage(text, 5000)

	payload := pushMessageRequest{
		To:       n.userID,
		Messages: messages,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, pushMessageURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+n.channelToken)

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code from LINE API: %d", resp.StatusCode)
	}

	return nil
}

func buildMessage(summaries []model.Summary) string {
	var sb strings.Builder
	sb.WriteString("📱 今日のギャル的テック速報！\n\n")

	for i, s := range summaries {
		sb.WriteString(fmt.Sprintf("━━━ %d. %s ━━━\n", i+1, s.Article.Title))
		sb.WriteString(s.Content)
		sb.WriteString("\n\n")
		sb.WriteString(fmt.Sprintf("🔗 %s\n", s.Article.URL))
		if i < len(summaries)-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func splitMessage(text string, maxLen int) []message {
	runes := []rune(text)
	if len(runes) <= maxLen {
		return []message{{Type: "text", Text: text}}
	}

	var messages []message
	for len(runes) > 0 {
		end := maxLen
		if end > len(runes) {
			end = len(runes)
		}
		messages = append(messages, message{
			Type: "text",
			Text: string(runes[:end]),
		})
		runes = runes[end:]
	}
	return messages
}
