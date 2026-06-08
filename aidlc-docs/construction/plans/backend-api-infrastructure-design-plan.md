# Infrastructure Design 計画 — Backend API（Unit 1）

**役割**: 承認済みのNFR設計（[nfr-design-patterns.md](../backend-api/nfr-design/nfr-design-patterns.md), [logical-components.md](../backend-api/nfr-design/logical-components.md)）の論理コンポーネントを、実際のインフラ要素・デプロイ構成にマッピングします。

> **注記**: ユーザーから「もう作り始めてください。その後の設計はすべて任せます」との明示的な指示があったため、本ステージでは詳細な質問リストの代わりに、これまでの決定事項（小規模MVP・特別な高可用性/スケーラビリティ不要・モノリス構成・PostgreSQL採用・特定クラウドの指定なし）から導かれる**軽量なインフラ構成案をAIが直接提示**します。内容に違和感があれば、完了メッセージの「Request Changes」で調整可能です。

---

## コンテキスト分析（NFR要件・NFR設計からの抽出）

- スケーラビリティ: 小規模MVP想定、特別な構成不要（[nfr-requirements.md](../backend-api/nfr-requirements/nfr-requirements.md)）
- 可用性: 特別な高可用性構成不要、障害時は手動対応
- デプロイ形態: 単一バイナリのモノリス（[nfr-design-patterns.md](../backend-api/nfr-design/nfr-design-patterns.md) §2）
- データベース: PostgreSQL（[tech-stack-decisions.md](../backend-api/nfr-requirements/tech-stack-decisions.md)）
- 基盤コンポーネント: ヘルスチェック・構造化ログ・環境変数設定・認証ミドルウェア（[logical-components.md](../backend-api/nfr-design/logical-components.md)）
- クラウドプロバイダの指定: requirements.md・これまでのQ&Aで特に指定なし → 特定ベンダーに依存しない、汎用的でシンプルな構成を採用

---

## AIによるインフラ構成の提案（決定事項として採用）

| カテゴリ | 決定事項 | 根拠 |
|---|---|---|
| **デプロイ環境** | コンテナ化（Docker）し、単一コンテナ/単一インスタンスとして任意のクラウド（AWS/GCP/Azure等のコンテナ実行サービス、またはRender/Fly.io等のPaaS）にデプロイ可能な構成とする。特定ベンダーへの依存を避け、`Dockerfile`を中心に汎用的に記述する | クラウドプロバイダの指定がなく、「小規模MVP・特別な高可用性/スケーラビリティ不要」という方針と一貫。Dockerコンテナ化により、どの環境でも一貫した実行が可能 |
| **コンピュート** | 最小構成のシングルインスタンス／シングルコンテナ。オートスケーリングは導入しない | NFR要件・NFR設計の「モノリスとしてシンプルにデプロイ」という方針に合致 |
| **ストレージ（DB）** | マネージドPostgreSQL（クラウドのマネージドサービス、または開発時は同一ホスト上のPostgreSQLコンテナ）を利用し、接続情報は環境変数（`DATABASE_URL`）経由で渡す | [logical-components.md](../backend-api/nfr-design/logical-components.md) の設定管理方針と一貫。マネージドサービスを使うことでバックアップ等の運用負荷を削減 |
| **メッセージング** | 不要。[business-logic-model.md](../backend-api/functional-design/business-logic-model.md) の `Notification.Publish` はアプリケーション内のインターフェース（疎結合だが同一プロセス内呼び出し）であり、外部メッセージブローカー（SQS/Kafka等）は導入しない | 「小規模MVP・モノリス」方針、および[application-design.md](../../inception/application-design/application-design.md) のハイブリッド・オーケストレーション方針と一貫 |
| **ネットワーキング** | デプロイ環境が提供するロードバランサ／リバースプロキシ経由でHTTPS終端を行い、コンテナへは内部ネットワーク経由でHTTP接続する。専用のAPI Gatewayは導入しない | NFR要件「HTTPS通信」を満たしつつ、過剰な構成（API Gateway等）は避ける |
| **監視・モニタリング** | [logical-components.md](../backend-api/nfr-design/logical-components.md) で定義した構造化ログ（`log/slog`、標準出力）とヘルスチェックエンドポイント（`GET /health`）をそのまま活用。デプロイ環境の標準ログ収集・死活監視機能と統合する。専用のAPM/メトリクス基盤は導入しない | 「特別な高可用性構成は不要、障害時は手動対応」「軽量・開発速度優先」の方針と一貫 |
| **共有インフラ** | 該当なし。ソロ／小規模チームでの開発・運用を想定しており（[unit-of-work-plan.md](unit-of-work-plan.md) Q3）、マルチテナンシーや他システムとのインフラ共有は考慮しない | unit-of-work決定事項と一貫 |

---

## 計画チェックリスト（実行する手順）

- [x] Step A: 機能設計・NFR設計を分析し、インフラ要素をマッピングするための方針を整理する → 上表のとおり整理済み（クラウド非依存のコンテナ化、マネージドPostgreSQL、外部メッセージング不要、汎用ロードバランサ、既存の構造化ログ/ヘルスチェックの活用、共有インフラなし）
- [x] Step B: `aidlc-docs/construction/backend-api/infrastructure-design/infrastructure-design.md` を作成する（インフラ要素のマッピングと選定根拠）→ デプロイ環境/コンピュート、ストレージ、ネットワーキング、メッセージング（不要）、モニタリング、設定管理、共有インフラ（該当なし）の7カテゴリをマッピング
- [x] Step C: `aidlc-docs/construction/backend-api/infrastructure-design/deployment-architecture.md` を作成する（デプロイアーキテクチャ図と構成説明）→ 本番環境構成図・ローカル開発環境構成図（Mermaid）とデプロイフロー、構成のポイントを整理
- [x] Step D: 完了メッセージを提示し、承認を得る

---

## 記入方法
本ステージでは、ユーザーからの委任に基づきAIが構成案を直接提示しています。内容について調整したい点があれば、完了メッセージ提示時に「Request Changes」を選択し、自由記述でご要望をお伝えください。
