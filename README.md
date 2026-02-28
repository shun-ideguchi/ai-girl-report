# ai-girl-report

Qiita の人気記事を毎日取得し、ギャルが分かりやすく要約して LINE に通知してくれるシステム。

難しい技術用語を「あ〜そういう感じね」と雰囲気で理解できるレベルに噛み砕いて伝えます。

## アーキテクチャ

```
[Qiita API] → [LLM (ギャル要約)] → [LINE Messaging API]
                     ↑
           GitHub Actions (1日1回)
```

DDD / クリーンアーキテクチャの構成を採用しています。

```
cmd/                          # エントリーポイント・DI
internal/
  domain/
    model/                    # エンティティ・値オブジェクト
    port/                     # インターフェース (ポート)
  usecase/                    # ユースケース
  infrastructure/             # 外部API実装 (アダプター)
    qiita/                    #   Qiita API クライアント
    openai/                   #   OpenAI Summarizer
    line/                     #   LINE Messaging API
```

## セットアップ

### 必要なもの

- Go 1.23+
- [OpenAI API Key](https://platform.openai.com/api-keys)
- [Qiita API Token](https://qiita.com/settings/tokens/new) (read_qiita スコープ)
- [LINE Messaging API](https://developers.line.biz/console/) のチャネルアクセストークン・ユーザーID

### ローカル実行

```bash
cp .env.example .env
# .env を編集して各種APIキーを設定

# 環境変数を読み込んで実行
export $(cat .env | xargs)
go run ./cmd/main.go
```

### GitHub Actions (本番)

リポジトリの Settings > Secrets and variables > Actions で以下を設定してください。

**Secrets:**

| Name | 説明 |
|------|------|
| `OPENAI_API_KEY` | OpenAI API キー |
| `QIITA_API_TOKEN` | Qiita API トークン |
| `LINE_CHANNEL_TOKEN` | LINE チャネルアクセストークン |
| `LINE_USER_ID` | 通知先の LINE ユーザーID |

**Variables (任意):**

| Name | デフォルト値 | 説明 |
|------|------------|------|
| `LLM_PROVIDER` | `openai` | LLM プロバイダー |
| `OPENAI_MODEL` | `gpt-4o-mini` | 使用するモデル |
| `ARTICLE_LIMIT` | `5` | 取得する記事数 |

毎日 JST 8:00 に自動実行されます。手動実行も Actions タブから可能です。

## LLM プロバイダーの切り替え

`LLM_PROVIDER` 環境変数を変更することで LLM を切り替えられます。
`port.Summarizer` インターフェースに準拠した実装を `internal/infrastructure/` に追加してください。

## ライセンス

MIT
