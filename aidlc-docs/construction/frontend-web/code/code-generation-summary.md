# Code Generation Summary — Frontend Web (Unit 2)

[frontend-web-code-generation-plan.md](../../plans/frontend-web-code-generation-plan.md) の全11ステップに基づき生成したコードのサマリーです。アプリケーションコードは `<WORKSPACE-ROOT>/frontend/` に配置されています。

## 生成物一覧

### プロジェクト基盤
- `frontend/package.json`, `vite.config.js`, `index.html`, `src/main.js`, `src/App.vue`
- `src/router/index.js` — 9画面のルーティング定義、認証ガード（未ログイン時は `/login` へ、アカウント種別不一致時は自分のホームへリダイレクト）
- `src/stores/auth.js` — Pinia `useAuthStore`（ログイン中アカウントの保持）
- `src/layouts/AppLayout.vue` — ヘッダー・ナビゲーション・通知バッジ・ログアウト
- `src/assets/main.css` — グローバルスタイル（カード、ボタン、フォーム、バッジ、モーダル等の共通クラス）

### モックAPIレイヤー
- `src/api/mock/db.js` — シードデータ（学生2名・企業2社・求人5件・応募2件・通知2件）と検索・通知発行のヘルパー関数。フィールド構成は [domain-entities.md](../../backend-api/functional-design/domain-entities.md) に準拠
- `src/api/mock/delay.js` — 擬似的なネットワーク遅延

### Auth モジュール（US-S1, US-C1）
- `features/auth/api.js` — `login`, `register`（メール形式・重複・パスワード長のバリデーション）
- `features/auth/views/LoginView.vue` — 学生/企業タブ切替のログイン・新規登録フォーム

### StudentProfile モジュール（US-S2）
- `features/studentprofile/api.js` — `getMyProfile`, `saveProfile`, `isProfileComplete`（Application モジュールと共有する完成度チェック）
- `features/studentprofile/components/SkillTagInput.vue`
- `features/studentprofile/views/StudentProfileView.vue`

### Search + Recommendation モジュール（US-S3, US-S4, US-S5）
- `features/search/api.js` — `searchJobs`（公開中の求人のみ対象）, `getJobDetail`, `getRecommendedJobs`（プロフィールの希望条件・自己紹介・スキルを加味したスコアリング、business-rules.md §4 の方針に準拠）
- `features/search/components/JobCard.vue`
- `features/search/views/JobSearchView.vue`（おすすめ求人セクションを統合表示）, `JobDetailView.vue`（応募導線・プロフィール未完成時の案内を含む）

### Application モジュール（US-S6, US-S7, US-C5, US-C6, US-C7）
- `features/application/api.js` — `applyToJob`（重複応募防止・プロフィール完成チェック・`NewApplicationReceived`通知発行）, `getMyApplications`, `withdrawApplication`（学生主体の辞退）, `getApplicantsByJob`, `updateApplicationStatus`（企業による一方向のステータス遷移検証・`ApplicationStatusChanged`通知発行）
- `features/application/components/StatusBadge.vue`, `ApplicantProfileModal.vue`
- `features/application/views/MyApplicationsView.vue`（学生向け：履歴表示・辞退操作）, `ApplicantsView.vue`（企業向け：プロフィール閲覧・ステータス更新の確認ダイアログ）

### CompanyJob モジュール（US-C2, US-C3, US-C4）
- `features/companyjob/api.js` — `getCompanyProfile`, `saveCompanyProfile`, `getMyJobPostings`, `createJobPosting`, `updateJobPosting`, `closeJobPosting`
- `features/companyjob/views/CompanyProfileView.vue`, `CompanyJobListView.vue`（公開停止の確認ダイアログ）, `CompanyJobFormView.vue`（新規登録・編集を兼用）

### Notification モジュール（US-S8）
- `features/notification/api.js` — `getMyNotifications`, `markAsRead`, `getUnreadCount`
- `features/notification/components/NotificationBadge.vue`（ヘッダーの未読件数バッジ）
- `features/notification/views/NotificationListView.vue`（未読/既読の視覚的区別、クリックで応募状況詳細へ遷移）

### テスト（Vitest）
- `features/studentprofile/__tests__/profileCompleteness.test.js`
- `features/application/__tests__/applyToJob.test.js`（重複応募防止、プロフィール未完成時のエラー、企業への新着通知）
- `features/application/__tests__/statusTransitions.test.js`（一方向のステータス遷移検証、最終状態からの遷移禁止、学生による辞退）
- `features/auth/__tests__/register.test.js`（メール重複・形式・パスワード長のバリデーション）
- `features/search/__tests__/searchJobs.test.js`（公開中求人のみ表示、キーワード検索、0件時の挙動）
- 全22テストが成功することを確認済み（`npm run test`）

### ドキュメント・デプロイ
- `frontend/README.md` — セットアップ手順、モックAPIである旨、Backend接続への切替方針、デモ用アカウント
- `frontend/Dockerfile`, `frontend/.env.example`

## ストーリートレーサビリティ

全15ストーリー（US-S1〜S8, US-C1〜C7）が各モジュールの画面・APIに過不足なく実装されています。対応関係は [unit-of-work-story-map.md](../../../inception/application-design/unit-of-work-story-map.md) を参照してください。
