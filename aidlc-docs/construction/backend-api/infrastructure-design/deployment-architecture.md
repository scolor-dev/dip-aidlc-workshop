# デプロイアーキテクチャ — Backend API

[infrastructure-design.md](infrastructure-design.md) で定義したインフラ要素のマッピングを、デプロイ構成図として整理します。

---

## 本番環境構成図

```mermaid
flowchart TB
    User[利用者<br/>学生・企業<br/>Frontend Web経由] -->|HTTPS| LB[ロードバランサ／<br/>リバースプロキシ<br/>TLS終端]
    LB -->|HTTP（内部ネットワーク）| App[Backend API コンテナ<br/>Goアプリケーション<br/>net/http + chi]
    App -->|DATABASE_URL 経由| DB[(マネージド<br/>PostgreSQL)]
    LB -.ヘルスチェック.-> App
    App -.構造化ログ（標準出力）.-> Logs[デプロイ環境の<br/>ログ収集機能]
    Env[環境変数／<br/>シークレット管理] -.設定注入.-> App
```

> 図の説明（テキスト代替）: 利用者（学生・企業、Frontend Web経由）からのHTTPSリクエストはロードバランサ／リバースプロキシでTLS終端され、内部ネットワーク経由でBackend APIコンテナ（単一インスタンス）にHTTPで転送されます。Backend APIは `DATABASE_URL` を介してマネージドPostgreSQLに接続します。ロードバランサはヘルスチェックエンドポイント（`GET /health`）でアプリケーションの正常性を確認し、アプリケーションは構造化ログを標準出力に書き出してデプロイ環境のログ収集機能に渡します。設定情報・機微情報は環境変数／シークレット管理機能を通じてアプリケーションに注入されます。

---

## ローカル開発環境構成図

```mermaid
flowchart LR
    Dev[開発者] -->|http://localhost:PORT| AppLocal[Backend API コンテナ<br/>docker-compose: app]
    AppLocal -->|DATABASE_URL| DBLocal[(PostgreSQL コンテナ<br/>docker-compose: db)]
    EnvLocal[.env ファイル] -.設定注入.-> AppLocal
```

> 図の説明（テキスト代替）: ローカル開発環境では `docker-compose` を用いて、Backend APIコンテナとPostgreSQLコンテナを同時に起動します。開発者は `localhost` 経由でアプリケーションにアクセスし、設定は `.env` ファイル（`.env.example` をコピーして作成）から読み込まれます。本番環境と同じコンテナイメージを使うことで、環境差異を最小化します。

---

## デプロイフロー（概要）

| ステップ | 内容 |
|---|---|
| 1. ビルド | `Dockerfile` を用いてGoアプリケーションをビルドし、コンテナイメージを作成する |
| 2. テスト | ユニットテスト・PBT（`rapid`）を実行し、品質を確認する（[build-and-test](../../../construction/build-and-test/) で詳細化） |
| 3. デプロイ | コンテナイメージをコンテナ実行サービス／PaaSにデプロイし、環境変数（`DATABASE_URL`, `JWT_SECRET`, `PORT`, `LOG_LEVEL` 等）を設定する |
| 4. ヘルスチェック | デプロイ環境が `GET /health` を呼び出し、正常性を確認したうえでトラフィックを切り替える |
| 5. 運用 | 構造化ログ・ヘルスチェック結果をデプロイ環境の標準機能で監視する。障害発生時は手動で対応する（[nfr-requirements.md](../nfr-requirements/nfr-requirements.md) §可用性 で確認済みの方針） |

---

## 構成のポイント

- **ベンダー非依存**: Dockerコンテナを基本単位とすることで、特定のクラウドプロバイダに縛られず、AWS/GCP/Azureの主要コンテナサービスやRender/Fly.io等のPaaSのいずれにもデプロイ可能
- **シンプルな単一インスタンス構成**: オートスケーリングや複数リージョン展開は行わず、「小規模MVP・特別な高可用性構成は不要」という方針に忠実な構成とした
- **本番・開発環境の一貫性**: 同一のコンテナイメージを本番・ローカル開発の両方で使用することで、環境差異によるトラブルを最小化する

これらの構成は [unit-of-work.md](../../../inception/application-design/unit-of-work.md) で定義したモノレポ構造（`/backend` ディレクトリ）を前提とし、Code Generationステージで `Dockerfile`、`docker-compose.yml`、`.env.example` 等の具体的な構成ファイルとして実装します。
