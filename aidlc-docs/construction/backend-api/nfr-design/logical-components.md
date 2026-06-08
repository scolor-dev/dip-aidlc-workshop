# 論理コンポーネント・インフラ要素 — Backend API

[backend-api-nfr-design-plan.md](../../plans/backend-api-nfr-design-plan.md) Question 5（回答A: 標準的な構成で十分）に基づき、アプリケーションを支える基盤的な論理コンポーネントを定義します。

---

## 1. ヘルスチェック

| 項目 | 内容 |
|---|---|
| エンドポイント | `GET /health`（認証不要） |
| 役割 | プロセスの起動状態とDB接続性を簡易的に確認し、`{"status": "ok"}` 形式で応答する |
| 用途 | デプロイ環境（コンテナオーケストレーション等）からの死活監視、開発時の動作確認 |

## 2. 構造化ログ

| 項目 | 内容 |
|---|---|
| 実装 | Go標準の `log/slog` を使用（[tech-stack-decisions.md](../nfr-requirements/tech-stack-decisions.md) で決定済み） |
| 出力内容 | リクエストログ（メソッド・パス・ステータスコード・処理時間）、エラーログ（スタック情報相当のコンテキスト）、主要な業務イベント（登録・応募・ステータス変更等） |
| 形式 | JSON形式の構造化ログとして標準出力に出力し、後からの集計・調査を容易にする |
| 適用方法 | HTTPミドルウェアとしてリクエスト単位のログを共通的に記録する |

## 3. 設定管理

| 項目 | 内容 |
|---|---|
| 方式 | 環境変数による設定管理（例: `DATABASE_URL`, `JWT_SECRET`, `PORT`, `LOG_LEVEL`） |
| 読み込み | アプリケーション起動時に環境変数を読み込み、構造体（`Config`）にまとめて各コンポーネントに渡す |
| ローカル開発 | `.env` ファイル＋サンプル（`.env.example`）を用意し、開発者が容易にセットアップできるようにする |

## 4. 認証ミドルウェア

| 項目 | 内容 |
|---|---|
| 役割 | リクエストヘッダーの `Authorization: Bearer <JWT>` を検証し、認証済みユーザー情報を `context.Context` に格納する |
| 適用範囲 | ログイン・新規登録・ヘルスチェックなど一部の公開エンドポイントを除く、すべての保護対象エンドポイント |
| 配置 | `net/http` + `chi` のミドルウェアチェーンとして共通的に組み込む（[nfr-design-patterns.md](nfr-design-patterns.md) §4 参照） |

## 5. エラーハンドリング・レスポンス変換

| 項目 | 内容 |
|---|---|
| 役割 | Service/Domainレイヤーから伝播したエラーを、Handlerレイヤーで統一されたJSON形式のエラーレスポンスとHTTPステータスコードに変換する |
| 形式例 | `{"error": {"code": "VALIDATION_ERROR", "message": "..."}}` |
| ログ連携 | 5xx系エラーは構造化ログに記録し、4xx系エラー（バリデーションエラー等）はクライアントへの応答に専念する |

---

## コンポーネント間の関係（リクエスト処理フロー）

```mermaid
flowchart LR
    Client[クライアント] --> MW1[ロギングミドルウェア]
    MW1 --> MW2[認証ミドルウェア]
    MW2 --> Handler[Handler]
    Handler --> Service[Service / Usecase]
    Service --> DataAccess[DataAccess]
    DataAccess --> DB[(PostgreSQL)]
    Handler --> ErrorMapper[エラーレスポンス変換]
    ErrorMapper --> Client
    Health[/GET /health/] -.認証不要.-> DB
```

> 図の説明（テキスト代替）: クライアントからのリクエストはロギングミドルウェア→認証ミドルウェアを経てHandlerに到達し、Handler→Service→DataAccess→PostgreSQLという標準的なレイヤードフローで処理されます。エラーはHandler層で統一フォーマットに変換されクライアントへ返却されます。ヘルスチェックエンドポイントは認証ミドルウェアを経由せず、DB接続性を直接確認します。

---

## まとめ

すべて「標準的な構成（ヘルスチェック・構造化ログ・環境変数設定）で十分」（Question 5 = A）という方針に基づいたシンプルな構成とし、メトリクス収集など追加の基盤コンポーネント（Question 5の選択肢B）は今回のスコープに含めません。これらのコンポーネントは [unit-of-work.md](../../../inception/application-design/unit-of-work.md) で定義したディレクトリ構造（`/backend/internal/...`）の共通基盤部分（例: `/backend/internal/platform` 等）として、Code Generationステージで実装します。
