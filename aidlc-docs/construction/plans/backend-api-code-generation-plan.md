# Code Generation 計画 — Backend API（Unit 1）

**役割**: 承認済みの全設計成果物（機能設計・NFR要件・NFR設計・インフラ設計）に基づき、Backend API（Go）のコード・テスト・関連ドキュメントを生成するための実行計画です。本計画は、Code Generation 実行段階における **唯一の真実の源（single source of truth）** となります。

> 本計画は、ユーザーからの「もう作り始めてください。その後の設計はすべて任せます」とのご指示を踏まえ、AIが自律的に詳細を判断して作成しました。内容に調整したい点があれば、完了メッセージ提示時に「Request Changes」でお知らせください。

---

## 1. ユニットコンテキスト

### 1.1 実装対象ストーリー（[unit-of-work-story-map.md](../../inception/application-design/unit-of-work-story-map.md) より）
Backend APIユニットは以下の全15ストーリーの業務ロジック・データ永続化・API提供を担います：

| モジュール | 対応ストーリー |
|---|---|
| Auth | US-S1, US-C1 |
| StudentProfile | US-S2（US-C6から参照） |
| CompanyJob | US-C2, US-C3, US-C4（US-S5から参照） |
| Search | US-S3（US-S5の遷移元） |
| Recommendation | US-S4 |
| Application | US-S6, US-S7, US-C5, US-C6, US-C7 |
| Notification | US-S8（US-S6, US-C7と連携） |

### 1.2 依存関係・対外インターフェース
- **依存ユニット**: なし（Backend APIは最も基盤となるユニット。Frontend WebはBackend APIにHTTP/REST経由で依存する一方向の関係）
- **対外インターフェース**: HTTP/REST API（JSON）。エンドポイント定義は [business-logic-model.md](../backend-api/functional-design/business-logic-model.md) のフローに基づき、API Layer生成時に確定する

### 1.3 データベースエンティティ（このユニットが所有）
[domain-entities.md](../backend-api/functional-design/domain-entities.md) で定義した6エンティティ: `Account`, `StudentProfile`, `CompanyProfile`, `JobPosting`, `Application`（+ `StatusChangeRecord`）, `Notification`

### 1.4 サービス境界・責務
[unit-of-work.md](../../inception/application-design/unit-of-work.md) で定義した7つの論理モジュール（Auth, StudentProfile, CompanyJob, Search, Recommendation, Application, Notification）を、[services.md](../../inception/application-design/services.md) のレイヤードアーキテクチャ（Handler → Service/Usecase → Component/Domain → DataAccess）に従い実装する

---

## 2. テスト対象プロパティの識別（PBT拡張: PBT-01 / コード生成計画への引き継ぎ）

> **補足**: Functional Designステージの完了時点ではPBT-01（テスト対象プロパティの識別）はアドバイザリ（非ブロッキング）として指摘されており、本計画にて識別結果を引き継ぎます（[business-rules.md](../backend-api/functional-design/business-rules.md) 参照）。

| プロパティ | カテゴリ | 対象 | 概要 |
|---|---|---|---|
| JSON シリアライズ/デシリアライズの往復 | Round-trip (PBT-02) | API LayerのDTO（リクエスト/レスポンス） | `Unmarshal(Marshal(x)) == x` がドメインオブジェクトについて成立する |
| JWTトークンの発行/検証の往復 | Round-trip (PBT-02) | Auth（認証ミドルウェア） | `Verify(Issue(claims)) == claims` が成立する（有効期限内） |
| パスワードハッシュ化の検証 | Round-trip相当 (PBT-02) | Auth | `bcrypt.CompareHashAndPassword(Hash(p), p) == true` が成立する |
| 応募の重複防止 | Invariant (PBT-03) | Application | 同一 (StudentID, JobID) の組み合わせの応募は常に高々1件しか存在しない |
| 選考ステータス遷移の正当性 | Invariant (PBT-03) | Application | ステータスは `Applied → InReview → (Offered \| Rejected)`、または学生による `Withdrawn` のみへ遷移し、それ以外の遷移は発生しない |
| プロフィール完了判定 | Invariant (PBT-03) | StudentProfile / CompanyJob | 「保存済みレコードが存在する ⇔ プロフィール完了」という関係が常に成立する |
| 求人検索結果の部分集合性 | Invariant (PBT-03) | Search | 検索結果は常に「公開中（オープン）求人」の部分集合であり、`closed` な求人を含まない |
| レコメンドスコアの範囲 | Invariant (PBT-03) | Recommendation | レコメンドスコアは常に定義された範囲内（例: 0以上の値）に収まる |
| 通知既読状態の遷移 | Invariant (PBT-03) | Notification | 既読状態は `unread → read` の一方向にのみ遷移し、`read → unread` には戻らない |

これらのプロパティは、Step 4・Step 7・Step 10 の単体テスト生成において `rapid`（[tech-stack-decisions.md](../backend-api/nfr-requirements/tech-stack-decisions.md) で選定済みのPBTフレームワーク）を用いたプロパティベーステストとして実装します。生成器（Generator）はドメイン制約を尊重したカスタム生成器（PBT-07）とし、シュリンク・シード値による再現性（PBT-08）はrapidの標準機能をそのまま活用し無効化しません。これらはGo標準の `testing` パッケージによる例示ベーステスト（PBT-10: 重要シナリオの固定例）と組み合わせて実装します。

---

## 3. コード配置ルール

- **アプリケーションコード**: ワークスペースルート直下 `/backend/`（[unit-of-work.md](../../inception/application-design/unit-of-work.md) のモノレポ構成に従う。`aidlc-docs/` には絶対に配置しない）
- **ドキュメント（マークダウン要約）**: `aidlc-docs/construction/backend-api/code/`
- **ビルド・設定ファイル**（`Dockerfile`, `docker-compose.yml`, `.env.example` 等）: ワークスペースルート直下

---

## 4. 実行ステップ

- [x] **Step 1: プロジェクト構造のセットアップ** → `/backend/go.mod`、`/backend/cmd/api/main.go`（chiルーター・ヘルスチェック・グレースフルシャットダウンを含むエントリーポイント）、`internal/platform/{config,logging,apperror,health}` の4つの共通基盤パッケージ、7モジュールおよび`testutil/generators`・`migrations`のディレクトリ雛形を作成
  - `/backend/go.mod`（モジュール定義）、`/backend/cmd/api/main.go`（エントリーポイント）を作成
  - `/backend/internal/platform/` 配下に共通基盤を作成: 設定管理（`config`：環境変数読み込み）、構造化ロギング（`logging`：`log/slog`ラッパー）、エラー型・エラーレスポンス変換（`apperror`）、ヘルスチェックハンドラー（`health`）
  - `/backend/internal/{auth, studentprofile, companyjob, search, recommendation, application, notification}/` の7モジュールディレクトリの雛形を作成
  - 参照: [logical-components.md](../backend-api/nfr-design/logical-components.md), [unit-of-work.md](../../inception/application-design/unit-of-work.md)

- [x] **Step 2: データベースマイグレーションスクリプトの生成** → `/backend/migrations/0001〜0006_*.sql` を作成（accounts, student_profiles, company_profiles, job_postings, applications + status_change_records, notifications）。重複応募防止のUNIQUE制約、メールアドレス一意インデックス、検索/通知用インデックスを含む
  - `/backend/migrations/` 配下にSQLマイグレーションファイルを作成（6エンティティ: `accounts`, `student_profiles`, `company_profiles`, `job_postings`, `applications`（+ `status_change_records`）, `notifications`）
  - [domain-entities.md](../backend-api/functional-design/domain-entities.md) の属性・関係性、[business-rules.md](../backend-api/functional-design/business-rules.md) の制約（一意制約: `(student_id, job_id)`、メールアドレス一意制約等）をスキーマに反映
  - 対応ストーリー: 全モジュール共通の基盤

- [x] **Step 3: ビジネスロジック（ドメイン・サービス層）の生成** → 7モジュール全てに domain（エンティティ・ステータス遷移ルール等）と service（ビジネスロジック）を実装。Auth（登録/ログイン、JWT発行検証、bcryptハッシュ）、StudentProfile（保存/取得/完了判定）、CompanyJob（企業プロフィール、求人CRUD・公開停止・所有権チェック）、Search（公開求人検索・部分集合性保証）、Recommendation（属性+テキスト/スキルスコアリング）、Application（応募提出・重複防止・ステータス遷移・通知発行）、Notification（Publisherインターフェース実装・一覧・既読化）を実装し、リポジトリインターフェースを各サービスで定義
  - 各モジュール（`internal/{module}/domain/`, `internal/{module}/service/`）に、エンティティ構造体、ビジネスルール（[business-rules.md](../backend-api/functional-design/business-rules.md)）、サービスロジック（[business-logic-model.md](../backend-api/functional-design/business-logic-model.md) の6フロー: 認証登録/ログイン、プロフィール管理、求人検索、応募提出、ステータス更新、通知管理）を実装
  - DataAccessへの依存はインターフェース（リポジトリインターフェース）として定義し、実装はStep 6で注入する
  - 通知発行は [application-design.md](../../inception/application-design/application-design.md) のハイブリッド・オーケストレーション方針に従い `Notification.Publish` インターフェース経由の疎結合呼び出しとする
  - 対応ストーリー: US-S1〜S8, US-C1〜C7（全15ストーリーの業務ロジック）

- [x] **Step 4: ビジネスロジックの単体テスト生成** → `internal/testutil/generators/generators.go` にPBT-07準拠のドメイン制約付きカスタム生成器（Email, Password, StudentProfile, JobPosting, ApplicationStatus, ValidTransitionSequence等）を集約。各モジュールに `*_test.go` を作成し、Go標準`testing`による例示ベーステスト（PBT-10: 登録/ログイン成功・失敗、プロフィール作成/更新、求人CRUD・所有権、検索フィルタ、レコメンドランキング、応募提出・通知発行、ステータス遷移、通知既読化等）と `rapid` によるInvariantプロパティテスト（PBT-03: ①メール一意性=Auth、②プロフィール完了判定=StudentProfile、③検索結果の部分集合性=Search、④レコメンドスコア範囲[0,5]=Recommendation、⑤ステータス遷移の正当性=Application/domain、⑥重複応募防止=Application/service、⑦通知既読状態の単方向遷移=Notification）を実装。シュリンク・再現性（PBT-08）はrapid標準機能をそのまま活用

- [x] **Step 5: ビジネスロジック生成の要約ドキュメント作成** → `aidlc-docs/construction/backend-api/code/business-logic-summary.md` を作成。7モジュールの domain/service 構成、生成器・例示ベーステスト・7件のInvariantプロパティテストの対応関係を一覧化

- [x] **Step 6: リポジトリ層（データアクセス層）の生成** → `internal/{module}/repository/` 配下に `pgx`(pgxpool)を用いたPostgreSQLアクセス実装を作成し、Step 3で定義した全リポジトリインターフェースを実装。Auth(`AccountRepository`)、StudentProfile(`Repository`=Upsert/FindByAccountID/FindByID)、CompanyJob(`CompanyRepository`, `JobRepository`)、Application(`Repository`=トランザクションでステータス更新と履歴追記を原子的に実行)、Notification(`Repository`)を実装。CompanyJobの`JobRepository`は単一構造体上にCreate/Update/FindByID/ListByCompanyID(companyjob)、Search/FindOpenByID(search)、ListOpen(recommendation)を実装し、Goの構造的型付けにより複数モジュールの狭いインターフェースを単一実装で充足(オーバーラップするリポジトリ能力の重複実装を回避)。キャッシュ層なし・DB直接クエリ・fail-fastエラー伝播(nfr-design-patterns.md方針)に準拠
  - 対応ストーリー: 全15ストーリー（データ永続化）

- [ ] **Step 7: リポジトリ層の単体テスト生成**
  - リポジトリインターフェースに対するテスト（テスト用DB接続、またはテスト用コンテナを用いた統合的な単体テスト）
  - `rapid` によるラウンドトリップ・プロパティテスト（本計画 §2: ドメインオブジェクトの保存→読み出しが元の値と一致することを検証する「DB write/read」ラウンドトリップ、PBT-02準拠）
  - 対応ストーリー: 全15ストーリー（データ永続化の正当性検証）

- [ ] **Step 8: リポジトリ層生成の要約ドキュメント作成**
  - `aidlc-docs/construction/backend-api/code/repository-layer-summary.md` を作成し、実装したリポジトリ一覧・テスト方針を要約

- [ ] **Step 9: APIレイヤー（HTTPハンドラー・ルーティング）の生成**
  - `internal/platform/httpserver/` にルーター設定（`chi`）、認証ミドルウェア（JWT検証、[nfr-design-patterns.md](../backend-api/nfr-design/nfr-design-patterns.md) §4）、ロギングミドルウェア、エラーレスポンス変換を実装
  - 各モジュールの `internal/{module}/handler/` にHTTPハンドラー、リクエスト/レスポンスDTO（JSON）を実装し、Step 3のサービス層を呼び出す
  - リソースレベルの認可チェック（自分の応募のみ閲覧可、自社の求人のみ編集可 等）を各ハンドラー/サービスに実装（[nfr-design-patterns.md](../backend-api/nfr-design/nfr-design-patterns.md) §4 の方針に従う）
  - `GET /health` エンドポイントを実装（[logical-components.md](../backend-api/nfr-design/logical-components.md) §1）
  - 対応ストーリー: 全15ストーリー（API提供）

- [ ] **Step 10: APIレイヤーの単体テスト生成**
  - Go標準 `testing` ＋ `httptest` による例示ベーステスト（主要エンドポイントの正常系・異常系: 認証必須エンドポイントへの未認証アクセス、バリデーションエラー、認可エラー 等）
  - `rapid` によるラウンドトリップ・プロパティテスト（本計画 §2: JSONシリアライズ/デシリアライズ、JWT発行/検証、パスワードハッシュ検証のラウンドトリップ、PBT-02準拠）
  - 対応ストーリー: 全15ストーリー（APIの正当性検証）

- [ ] **Step 11: APIレイヤー生成の要約ドキュメント作成**
  - `aidlc-docs/construction/backend-api/code/api-layer-summary.md` を作成し、実装したエンドポイント一覧（HTTPメソッド・パス・概要）・ミドルウェア構成・テスト方針を要約

- [ ] **Step 12: ドキュメント生成（README・API概要）**
  - `/backend/README.md`（セットアップ手順、ローカル実行方法、テスト実行方法、ディレクトリ構成の説明）を作成
  - `aidlc-docs/construction/backend-api/code/api-overview.md`（エンドポイント一覧・概要をまとめたAPI概要ドキュメント。[tech-stack-decisions.md](../backend-api/nfr-requirements/tech-stack-decisions.md) §7 の方針に従い、詳細なOpenAPI仕様は対象外としREADMEレベルの概要に留める）を作成

- [ ] **Step 13: デプロイ関連アーティファクトの生成**
  - `/backend/Dockerfile`（マルチステージビルド、軽量ベースイメージ）
  - `/docker-compose.yml`（アプリケーションコンテナ＋PostgreSQLコンテナのローカル開発構成、[deployment-architecture.md](../backend-api/infrastructure-design/deployment-architecture.md) のローカル開発環境構成図に従う）
  - `/backend/.env.example`（`DATABASE_URL`, `JWT_SECRET`, `PORT`, `LOG_LEVEL` 等の環境変数サンプル）
  - 参照: [infrastructure-design.md](../backend-api/infrastructure-design/infrastructure-design.md), [deployment-architecture.md](../backend-api/infrastructure-design/deployment-architecture.md)

---

## 5. PBTコンプライアンスの確認方針

Code Generation（生成段階）完了時に、以下の観点で PBT-02, PBT-03, PBT-07, PBT-08, PBT-10（Partial適用でブロッキングのルール、および本計画§2で識別した範囲）の遵守状況を確認し、完了メッセージで報告します:

| ルール | 確認内容 |
|---|---|
| PBT-02（ラウンドトリップ） | JSON (de)serialization、JWT発行/検証、パスワードハッシュ検証、DB write/read のラウンドトリップテストが存在するか |
| PBT-03（不変条件） | 重複防止、ステータス遷移、プロフィール完了判定、検索結果の部分集合性、レコメンドスコア範囲、通知既読遷移の不変条件テストが存在するか |
| PBT-07（生成器の品質） | ドメインオブジェクト用のカスタム生成器が定義され、再利用可能な形で集約されているか |
| PBT-08（シュリンク・再現性） | `rapid` のシュリンク機能を無効化していないか、失敗時にシード値が出力されるか |
| PBT-10（補完的テスト戦略） | 重要な業務シナリオに例示ベーステストが存在し、PBTのみに依存していないか |

---

## 6. 実行に関する注記

- 本計画はステップ番号順に実行し、各ステップ完了時に直ちにチェックボックスを `[x]` に更新する（CLAUDE.mdの必須ルール）
- ハードコードされたロジックは追加せず、本計画に記載された内容のみを実行する
- 各ステップ完了時に、対応するストーリーの実装状況を追跡する
- 全ステップ完了後、標準形式の完了メッセージ（2択: 🔧 Request Changes / ✅ Continue to Next Stage）を提示する
