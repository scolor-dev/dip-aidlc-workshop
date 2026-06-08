# Code Generation Plan — Frontend Web (Unit 2)

## ユニットコンテキスト

- **技術スタック**: Vue 3 + Vite + Vue Router + Pinia
- **コード配置**: `<WORKSPACE-ROOT>/frontend/`（[unit-of-work.md](../inception/application-design/unit-of-work.md) のモノレポ構成に準拠）
- **対応ストーリー**: 全15ストーリー（US-S1〜S8, US-C1〜C7）。詳細な画面・モジュール対応は [frontend-components.md](../construction/frontend-web/functional-design/frontend-components.md) §1〜§2を参照
- **API連携**: ユーザー指示によりモック実装（`src/api/mock/`）。Backend Unit 1 の完成・統合は別途行う前提で、今回はモックAPIに対して結合した状態の動くSPAを生成する
- **設計根拠**: [frontend-components.md](../construction/frontend-web/functional-design/frontend-components.md)（簡易版Functional Design、承認済み）

## 実行ステップ

- [x] **Step 1: プロジェクト構造のセットアップ**
  - `/frontend/package.json`, `vite.config.js`, `index.html`, `src/main.js`
  - `src/router/index.js`（9画面のルーティング定義、認証ガード）
  - `src/stores/auth.js`（Pinia, `useAuthStore`）
  - `src/layouts/AppLayout.vue`（ヘッダー・ナビゲーション・通知バッジ）
  - グローバルスタイル `src/assets/main.css`
  - `src/features/{auth,studentprofile,search,application,companyjob,notification}/` のディレクトリ雛形

- [x] **Step 2: モックAPIレイヤー・シードデータの生成**
  - `src/api/mock/db.js`（学生2名・企業2社・求人5件・応募数件・通知数件のシードデータ。[domain-entities.md](../construction/backend-api/functional-design/domain-entities.md) のフィールド構成に準拠）
  - `src/api/mock/delay.js`（擬似遅延ユーティリティ）
  - 各モジュールから利用する関数シグネチャの土台（後続ステップで各 `api.js` から参照）

- [x] **Step 3: Auth モジュールの生成** → US-S1, US-C1
  - `features/auth/views/LoginView.vue`（学生/企業タブ切替のログイン・新規登録フォーム、バリデーション）
  - `features/auth/api.js`（`login`, `register`）
  - `stores/auth.js` との連携実装

- [x] **Step 4: StudentProfile モジュールの生成** → US-S2
  - `features/studentprofile/views/StudentProfileView.vue`
  - `features/studentprofile/components/SkillTagInput.vue`
  - `features/studentprofile/api.js`（`getMyProfile`, `saveProfile`）

- [x] **Step 5: Search + Recommendation モジュールの生成** → US-S3, US-S4, US-S5
  - `features/search/views/JobSearchView.vue`（検索フィルタ＋一覧＋おすすめ求人セクション）
  - `features/search/views/JobDetailView.vue`
  - `features/search/components/JobCard.vue`
  - `features/search/api.js`（`searchJobs`, `getJobDetail`, `getRecommendedJobs`）

- [x] **Step 6: Application モジュールの生成** → US-S6, US-S7, US-C5, US-C6, US-C7
  - `features/application/views/MyApplicationsView.vue`（学生向け：応募一覧・ステータス履歴・辞退）
  - `features/application/views/ApplicantsView.vue`（企業向け：応募者一覧・ステータス更新）
  - `features/application/components/StatusBadge.vue`, `ApplicantProfileModal.vue`
  - `features/application/api.js`（`applyToJob`, `getMyApplications`, `withdrawApplication`, `getApplicantsByJob`, `updateApplicationStatus`）
  - 応募時のプロフィール完成チェック・重複応募エラーのハンドリング

- [x] **Step 7: CompanyJob モジュールの生成** → US-C2, US-C3, US-C4
  - `features/companyjob/views/CompanyProfileView.vue`
  - `features/companyjob/views/CompanyJobListView.vue`（一覧・公開停止確認ダイアログ）
  - `features/companyjob/views/CompanyJobFormView.vue`（新規登録・編集フォーム）
  - `features/companyjob/api.js`（`getCompanyProfile`, `saveCompanyProfile`, `getMyJobPostings`, `createJobPosting`, `updateJobPosting`, `closeJobPosting`）

- [x] **Step 8: Notification モジュールの生成** → US-S8
  - `features/notification/views/NotificationListView.vue`
  - `features/notification/components/NotificationBadge.vue`（`AppLayout` から参照）
  - `features/notification/api.js`（`getMyNotifications`, `markAsRead`）
  - ステータス変更時の通知発行（モックAPI内でApplication更新と連動）

- [x] **Step 9: 軽量テストの生成（Vitest）**
  - モックAPI層（重複応募防止・ステータス遷移・プロフィール完成チェック等の主要ロジック）に対する単体テスト
  - `vitest.config.js` / 必要な設定ファイル

- [x] **Step 10: ドキュメント生成**
  - `frontend/README.md`（セットアップ手順、起動方法、モックAPIである旨、Backend接続への切替方法の指針）
  - `aidlc-docs/construction/frontend-web/code/` 配下に生成内容のサマリーを作成

- [x] **Step 11: デプロイ関連アーティファクトの生成**
  - `frontend/Dockerfile`（ビルド＋静的配信。Backend Unit 1 と同様にコンテナでデプロイ可能な構成）
  - `frontend/.env.example`（API接続先切替用の環境変数雛形。現状はモックを使用する旨を明記）

## ストーリートレーサビリティ

全15ストーリー（US-S1〜S8, US-C1〜C7）が Step 3〜8 の各モジュール生成でカバーされます。詳細な対応は [unit-of-work-story-map.md](../inception/application-design/unit-of-work-story-map.md) を参照。
