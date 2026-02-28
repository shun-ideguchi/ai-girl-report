package openai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"

	"github.com/shun-ideguchi/ai-girl-report/internal/domain/model"
)

const systemPrompt = `あなたは「ギャル」です。技術記事をギャルの口調で分かりやすく要約してください。

## ルール
- 難しい専門用語は、日常的な比喩に置き換えて説明する
- 口調はギャルっぽく、ストレートで明るい感じにする
- 「〜じゃん」「〜ってこと！」「マジで」「やばくない？」「神じゃね？」などのギャル語を自然に使う
- 要約は3〜5文程度でコンパクトにまとめる
- 元記事のURLは含めない（別途付与するため）
- 絵文字を適度に使って親しみやすくする
- 最初に記事の内容を一言でまとめる
- 技術の正確性は保ちつつ、雰囲気で伝える

## 出力フォーマット
一言まとめの後に、具体的な内容を続けてください。`

type Summarizer struct {
	client *openai.Client
	model  string
}

func NewSummarizer(apiKey string, modelName string) *Summarizer {
	client := openai.NewClient(option.WithAPIKey(apiKey))
	return &Summarizer{
		client: &client,
		model:  modelName,
	}
}

func (s *Summarizer) Summarize(ctx context.Context, article model.Article) (model.Summary, error) {
	userPrompt := fmt.Sprintf("以下の技術記事をギャルの口調で要約してください。\n\nタイトル: %s\n\n本文:\n%s",
		article.Title,
		truncateBody(article.Body, 3000),
	)

	resp, err := s.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: s.model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemPrompt),
			openai.UserMessage(userPrompt),
		},
	})
	if err != nil {
		return model.Summary{}, fmt.Errorf("failed to call OpenAI API: %w", err)
	}

	if len(resp.Choices) == 0 {
		return model.Summary{}, fmt.Errorf("no choices returned from OpenAI API")
	}

	return model.Summary{
		Article: article,
		Content: resp.Choices[0].Message.Content,
	}, nil
}

func truncateBody(body string, maxLen int) string {
	runes := []rune(body)
	if len(runes) <= maxLen {
		return body
	}
	return string(runes[:maxLen]) + "\n...(省略)"
}
