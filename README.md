# ai-girl-report

Qiita の人気記事を毎日取得し、ギャルが分かりやすく要約して LINE に通知してくれるシステム。

難しい技術用語を「あ〜そういう感じね」と雰囲気で理解できるレベルに噛み砕いて伝えます。

## コンセプト

技術記事は正確さ・網羅性・厳密さを重視するため、どうしても文章が硬くなりがちです。
特に初めて触れる技術に関しては、完璧な定義よりも **「あ〜そういう感じね」の第一歩** が大事だと考えています。

ギャルの口調はストレートで比喩が大胆。難しい概念を空気ごと砕いて、感情で届けてくれます。
このプロダクトは **「雰囲気理解」** を第一の目的に、毎日の技術キャッチアップを楽しく・ラクにすることを目指しています。

## 機能

- **人気記事の自動取得** - Qiita API から前日のストック数が多い記事を毎日取得
- **ギャル口調での要約生成** - LLM（OpenAI）が記事の要点をギャルの言葉で再構成
- **LINE プッシュ通知** - 要約を毎朝 LINE に自動配信（JST 8:00）
- **記事の重複排除** - 送信済み記事を GitHub Actions Cache で記録し、同じ記事の再送を防止

## サンプル出力

たとえば AWS SQS の説明。

**通常の説明:**

> フルマネージド型のメッセージキューイングサービスであり、分散システム間の疎結合を実現します。

**ギャル要約:**

> いやそれさ、メッセージ預かってくれるロッカー的なやつじゃん？神じゃね？ 💅

LINE には以下のような形式で届きます:

```
📱 今日のギャル的テック速報！

━━━ 1. Amazon SQSについて解説してみた ━━━
いやそれさ、メッセージ預かってくれるロッカー的なやつじゃん？
システム同士が直接やりとりしなくても、間に挟まって
順番待ちしてくれる優等生ってこと〜！マジ神じゃね？ ✨

🔗 https://qiita.com/example/items/xxxxx
```

## 技術スタック

| カテゴリ | 技術 |
|---------|------|
| 言語 | Go |
| LLM | OpenAI API (gpt-4o-mini) |
| 記事取得 | Qiita API v2 |
| 通知 | LINE Messaging API |
| 定期実行 | GitHub Actions (cron) |
| 設計 | DDD / クリーンアーキテクチャ |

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
    cache/                    #   送信済み記事キャッシュ (JSON)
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

go run ./cmd/main.go
```

`.env` ファイルは `godotenv` により自動で読み込まれます。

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
| `CACHE_PATH` | `.cache/sent_articles.json` | 送信済み記事の保存先 |

毎日 JST 8:00 に自動実行されます。手動実行も Actions タブから可能です。

送信済み記事の重複排除には GitHub Actions Cache を使用しており、過去 7 日間に送信した記事を自動的に記録・除外します。

## LLM プロバイダーの切り替え

`LLM_PROVIDER` 環境変数を変更することで LLM を切り替えられます。
`port.Summarizer` インターフェースに準拠した実装を `internal/infrastructure/` に追加してください。

## ライセンス

MIT
