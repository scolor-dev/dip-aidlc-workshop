# Frontend Functional Design — Frontend Web (Vue)

> 本ドキュメントは、ユーザーの指示「設計を踏まえてフロントを書いて」「APIはモックでいいよ」を踏まえ、**簡易版Functional Design**として作成しました。Backend API の完成を待たず、[application-design.md](../../../inception/application-design/application-design.md) と [unit-of-work.md](../../../inception/application-design/unit-of-work.md) で定義済みの「7機能モジュールのミラー構成」を設計根拠とし、AIが標準的な構成を提案する形でまとめています（詳細なQ&Aラウンドは省略）。

## 0. 前提・方針

- **技術スタック**: Vue 3 + Vite + Vue Router + Pinia（状態管理）。スタイリングは軽量なCSS（フレームワーク無し、最小限のグローバルスタイル）
- **API連携**: 本物の Backend API は呼び出さず、**モックAPIレイヤー**（`src/api/mock/`）を実装する。各モジュールのAPIクライアントは関数シグネチャ・レスポンス形を Backend の[ドメインエンティティ定義](../../backend-api/functional-design/domain-entities.md)に揃え、内部でメモリ上のシードデータを返す（擬似的な遅延・エラーケースを再現）
  - 将来 Backend が完成した際は、このAPIクライアント層の実装だけを `fetch`/`axios` ベースの実装に差し替えれば良いように、インターフェースを統一する
- **認証状態**: ログイン中のアカウント（Student / Company）は Pinia ストア（`useAuthStore`）にメモリ保持。ページリロード時はモックなので再ログインを求める簡易実装でよい
- **画面遷移**: Vue Router によるSPA構成。Studentエリア・Companyエリアでレイアウトを分離

## 1. 画面一覧（ルーティング）

| パス | 画面名 | 対応モジュール | 対応ストーリー |
|---|---|---|---|
| `/login` | ログイン・新規登録（学生/企業共通、タブ切替） | Auth | US-S1, US-C1 |
| `/student/profile` | 学生プロフィール作成・編集 | StudentProfile | US-S2 |
| `/student/search` | 求人検索・一覧（おすすめ求人を上部に統合表示） | Search, Recommendation | US-S3, US-S4 |
| `/student/jobs/:jobId` | 求人詳細 | Search（CompanyJob参照） | US-S5, US-S6 |
| `/student/applications` | 応募状況一覧 | Application | US-S7 |
| `/student/notifications` | 通知一覧 | Notification | US-S8 |
| `/company/profile` | 企業プロフィール作成・編集 | CompanyJob | US-C2 |
| `/company/jobs` | 求人一覧・登録・編集・公開停止 | CompanyJob | US-C3, US-C4 |
| `/company/jobs/:jobId/applicants` | 応募者一覧・選考ステータス更新 | Application | US-C5, US-C6, US-C7 |

共通レイアウト: ヘッダー（ロゴ、ナビゲーション、通知バッジ、ログアウト）を `AppLayout.vue` として実装し、`student`/`company` 配下の画面で共有する。

## 2. フィーチャーモジュール構成（コンポーネント階層）

各モジュールは `src/features/{module}/` に配置し、以下を含む:
- `views/` … ルーティング対象のページコンポーネント
- `components/` … ページ内で使う部品コンポーネント
- `api.js` … モックAPIクライアント（該当モジュールのエンドポイント相当の関数群）
- `store.js`（必要なモジュールのみ） … Pinia ストア

### 2.1 Auth
- `views/LoginView.vue` … ログイン/新規登録フォーム（タブで学生・企業を切替）、バリデーションエラー表示
- `api.js`: `login(email, password)`, `register(email, password, accountType)`
- 状態: `useAuthStore`（`currentUser`, `accountType`, `isAuthenticated`）

### 2.2 StudentProfile
- `views/StudentProfileView.vue` … 基本情報・自己紹介・スキル・希望条件の入力フォーム＋保存後の閲覧表示
- `components/SkillTagInput.vue` … スキルのタグ入力部品
- `api.js`: `getMyProfile()`, `saveProfile(profile)`

### 2.3 Search（+ Recommendation統合）
- `views/JobSearchView.vue` … キーワード/業種/職種/勤務地での絞り込み検索＋一覧表示。上部に「おすすめ求人」セクションを統合表示（プロフィール未入力時は案内メッセージ）
- `views/JobDetailView.vue` … 求人詳細（職種・業務内容・条件・企業情報）＋応募ボタン
- `components/JobCard.vue` … 一覧用の求人カード部品（検索結果・おすすめ共通）
- `api.js`: `searchJobs(filters)`, `getJobDetail(jobId)`, `getRecommendedJobs()`

### 2.4 Application
- `views/MyApplicationsView.vue`（学生向け） … 応募済み求人とステータスを一覧表示、ステータス変更履歴の表示、辞退操作
- `views/ApplicantsView.vue`（企業向け） … 求人ごとの応募者一覧、応募者プロフィールへの遷移、ステータス更新操作（確認ダイアログ付き）
- `components/StatusBadge.vue` … ステータス（応募済み/選考中/内定/不採用/辞退）を色分け表示する共通バッジ
- `components/ApplicantProfileModal.vue` … 応募者のプロフィールをモーダル表示
- `api.js`: `applyToJob(jobId)`, `getMyApplications()`, `withdrawApplication(applicationId)`, `getApplicantsByJob(jobId)`, `updateApplicationStatus(applicationId, newStatus)`

### 2.5 CompanyJob
- `views/CompanyProfileView.vue` … 企業プロフィール（企業名・事業内容・社風・規模）の入力・編集
- `views/CompanyJobListView.vue` … 自社求人の一覧、新規登録、公開停止操作（確認ダイアログ付き）
- `views/CompanyJobFormView.vue` … 求人の新規登録・編集フォーム（職種・業務内容・条件・勤務地）
- `api.js`: `getCompanyProfile()`, `saveCompanyProfile(profile)`, `getMyJobPostings()`, `createJobPosting(job)`, `updateJobPosting(jobId, job)`, `closeJobPosting(jobId)`

### 2.6 Notification
- `views/NotificationListView.vue` … 通知一覧（未読/既読の視覚的区別、クリックで該当の応募状況詳細へ遷移）
- `components/NotificationBadge.vue` … ヘッダーに表示する未読件数バッジ（`AppLayout`から参照）
- `api.js`: `getMyNotifications()`, `markAsRead(notificationId)`

## 3. 画面遷移フロー（主要ジャーニー）

```
[/login] --学生ログイン成功--> [/student/search] --詳細へ--> [/student/jobs/:jobId] --応募--> (応募完了メッセージ) --> [/student/applications]
                                     ^                                                                              |
                                     |                                                          通知クリック        v
[/student/notifications] <---------- AppLayout（通知バッジ） <---------------------------------------------- [ステータス更新時に通知発行]

[/login] --企業ログイン成功--> [/company/jobs] --新規登録/編集--> [/company/jobs/:jobId/applicants] --ステータス更新--> (学生へ通知発行)
```

## 4. フォームバリデーションルール（主要画面）

- **ログイン/新規登録**: メールアドレス形式チェック、パスワード必須・最小文字数、登録時はメールアドレス重複チェック（モックAPIでシードデータと照合してエラーを再現）
- **学生プロフィール**: 氏名・大学名・学年を必須項目とし、未入力時は保存をブロックしてエラーメッセージ表示
- **企業プロフィール**: 企業名を必須項目とする
- **求人登録/編集**: 職種・業務内容・勤務地を必須項目とする
- **応募**: プロフィールが未完成（必須項目未入力）の場合は応募ボタン押下時に「プロフィールを先に入力してください」と案内し、プロフィール画面へ誘導（US-S6 受け入れ基準に対応）
- **重複応募防止**: モックAPI内で同一 (StudentID, JobID) の応募が既に存在する場合はエラーを返し、画面上でメッセージ表示

## 5. モックAPI設計方針

- `src/api/mock/db.js` … メモリ上のシードデータ（学生2名、企業2社、求人5件程度、応募データ数件、通知データ数件）を保持。Backend の [domain-entities.md](../../backend-api/functional-design/domain-entities.md) のフィールド構成に準拠
- `src/api/mock/delay.js` … `await delay(200~500ms)` で擬似的なネットワーク遅延を再現し、ローディング表示の検証を可能にする
- 各モジュールの `api.js` はこのモック層を呼び出し、Promiseベースで結果を返す（Backend実装後の差し替えを想定したインターフェース）
- ステータス更新・応募作成などの操作はメモリ上のシードデータを書き換え、リアクティブに画面へ反映する

## 6. 対応ストーリー・カバレッジ確認

[unit-of-work-story-map.md](../../../inception/application-design/unit-of-work-story-map.md) の Frontend Web 列に記載された全15ストーリー（7モジュール）が、上記の画面・コンポーネント・APIに過不足なく割り当てられていることを確認しました。
