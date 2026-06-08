# バックエンドAPI - ビジネスロジック層 (Domain / Service) サマリー

本ドキュメントは、コード生成計画 Step 3（ドメイン・サービス層の生成）と Step 4（単体テスト生成）の成果物のサマリーです。
詳細はソースコード本体（`/backend/internal/{module}/domain/`, `/backend/internal/{module}/service/`）を参照してください。

## 1. モジュール構成と実装内容

| モジュール | domain (エンティティ・ルール) | service (ビジネスロジック) | 主なリポジトリインターフェース |
|---|---|---|---|
| Auth | `Account`, `AccountType` | `AuthService`(Register/Login), `HashPassword`/`VerifyPassword`, `jwt.Issuer`(Issue/Parse) | `AccountRepository`, `TokenIssuer` |
| StudentProfile | `StudentProfile`, `BasicInfo`, `DesiredConditions` | `ProfileService`(Save/Get/IsComplete) | `ProfileRepository` |
| CompanyJob | `CompanyProfile`, `JobPosting`, `JobStatus`, `JobConditions` | `CompanyService`(SaveProfile/GetProfile), `JobService`(Create/Update/Close/Get/ListOwn + 所有権チェック) | `CompanyRepository`, `JobRepository` |
| Search | (CompanyJobのdomainを再利用) | `SearchService`(SearchJobs/GetJobDetail) | `JobSearchRepository` |
| Recommendation | (Student/CompanyJobのdomainを再利用) | `RecommendationService`(GetRecommendedJobs, attributeScore/textSkillScore) | `ProfileRepository`(narrow), `JobRepository`(narrow) |
| Application | `Application`, `Status`, `Actor`, `StatusChangeRecord`, `CanTransition` | `ApplicationService`(Submit/ListForStudent/ListApplicantsForJob/GetApplicantProfile/UpdateStatusByCompany/Withdraw) | `ApplicationRepository`, `StudentProfileLookup`, `JobLookup`, `CompanyLookup` |
| Notification | `Notification`, `EventType` | `NotificationService`(Publish/List/MarkAsRead) — `notification.Publisher` を実装 | `Repository` |

横断的な「疎結合な Notification.Publish インターフェース」は `internal/notification`（親パッケージ）に `Publisher`/`Event`/`EventType` として定義し、Application 等の発行側は実装詳細を知らずにイベントを発行できます（ハイブリッド・オーケストレーション方針 — application-design.md）。

## 2. 単体テストの構成（Step 4成果物）

### 2.1 再利用可能なカスタム生成器（PBT-07準拠）

`internal/testutil/generators/generators.go` に集約。ドメイン制約を尊重した生成器を提供し、各モジュールのプロパティテストから再利用します。

- `Email` / `Password`: 実在しそうな形式・現実的な長さに制約
- `StudentProfile` / `JobPosting` / `JobConditions` / `DesiredConditions` / `Skills`: 構造的に妥当でドメイン語彙（業種・職種・勤務地・スキル）に基づく値を生成
- `OpenJobPosting`: ステータスを `open` に固定した特殊化
- `ApplicationStatus`: 既知の5ステータスから抽出
- `ValidTransitionSequence`: `domain.CanTransition` が許可する遷移のみをたどる有効な遷移列を生成（エッジケースを含む帰納的検証に利用）

### 2.2 例示ベーステスト（PBT-10: 重要シナリオの固定例）

Go標準 `testing` + `testify`（assert/require）+ テーブル駆動・フェイクリポジトリパターンで、各サービスの主要シナリオ（成功/失敗/権限/前提条件）を検証:

- Auth: 登録成功・メール重複・不正アカウント種別・ログイン成功/失敗（パスワード誤り・未登録メール）
- StudentProfile: 作成→編集が同一プロフィールを更新すること、必須項目検証、未存在時のNotFound、完了判定の前後比較
- CompanyJob: 企業プロフィールの作成/編集、求人公開/編集/公開停止の所有権チェック（自社のみ操作可）、自社求人一覧
- Search: キーワード/職種/勤務地によるフィルタ、公開停止求人の除外、詳細取得での非公開求人の扱い
- Recommendation: 完全プロフィール前提条件、属性/スキル一致度に基づくランキング順序
- Application: 応募成功と通知発行、重複応募の拒否、プロフィール未完了時の拒否、ステータス変更の所有権・遷移検証、学生による取り下げのスコープ検証
- Notification: イベント発行と永続化、解決失敗時のベストエフォート動作（パニックしない・永続化しない）、既読化のスコープ（自分宛のみ）

### 2.3 プロパティベーステスト（PBT-03: Invariantプロパティ、`rapid`使用）

本計画 §2 で識別した7件のInvariantプロパティをすべて実装しました（カバレッジ100%）:

| # | プロパティ | 実装場所 | 検証内容 |
|---|---|---|---|
| 1 | メール一意性 | `auth/service` | 正規化後に同一となるメールでの2回目の登録は必ず`CONFLICT`で拒否される（大文字小文字・前後空白のバリエーションを生成器で網羅） |
| 2 | プロフィール完了判定 | `studentprofile/service` | 「一度でも保存されていれば完了」というルールを、保存前後・複数回保存・任意フィールド内容に対して検証 |
| 3 | 検索結果の部分集合性 | `search/service` | 任意の検索条件・公開/非公開混在データに対し、結果が常に「実在する公開求人」の部分集合であること |
| 4 | レコメンドスコア範囲 | `recommendation/service` | `attributeScore [0,3]` + `textSkillScore [0,2]` の合計が常に `[0,5]` に収まること、スコア降順ソートの整合性 |
| 5 | ステータス遷移の正当性 | `application/domain` | `CanTransition` を独立記述したオラクルと全数比較、最終状態からの遷移不可、有効遷移列の生成器が生成した手順がすべて受理されること |
| 6 | 重複応募防止 | `application/service` | (学生, 求人)ペアごとに最大1件という不変条件を、複数学生×複数求人×複数回呼び出しの組み合わせで検証し、永続化されたデータとの突合も実施 |
| 7 | 通知既読状態の単方向遷移 | `notification/service` | 既読フラグが unread→read の一方向にのみ遷移し、複数回の既読化が冪等であること |

シュリンク・シード値による再現性（PBT-08）は `rapid` の標準機能をそのまま利用し、無効化や独自実装は行っていません。

## 3. 設計上の留意点

- すべてのサービスはコンシューマ定義の狭いインターフェース（例: `StudentProfileLookup`, `JobLookup`, `CompanyLookup`）に依存しており、テストでは軽量なインメモリ・フェイク実装で代替しています。Step 6（リポジトリ層）では、これらのインターフェースを満たす pgx ベースの実装を提供します。
- `domain.CanTransition`（Application）と `attributeScore`/`textSkillScore`（Recommendation）は、それぞれ「ステータス遷移」「スコア範囲」のInvariantを単一の場所で保証する設計とし、プロパティテストのオラクルとして直接利用しています。
- `notification.Publisher` はベストエフォート（失敗してもビジネス操作の成功を妨げない）であり、テストでも「発行の試行」を記録するフェイクで検証しています。
