# 業務ロジックモデル — Backend API

[application-design.md](../../../inception/application-design/application-design.md) のコンポーネント・サービス定義をベースに、主要な業務フローの詳細な処理ロジックを定義します。各フローは [domain-entities.md](domain-entities.md) のエンティティと [business-rules.md](business-rules.md) のルールに従って実行されます。

---

## 1. アカウント登録・ログイン（Auth）— US-S1, US-C1

### 登録フロー（`Register`）
1. 入力されたメールアドレスの一意性を確認する（[business-rules.md](business-rules.md) §6）。重複していればエラーを返す
2. パスワードをハッシュ化する
3. `AccountType`（Student / Company）に応じて `Account` レコードを作成する
4. 作成された `Account` に対応する空の `StudentProfile` または `CompanyProfile` を初期化する（任意: 詳細はAPI設計時に決定）
5. 認証トークンを発行して返却する

### ログインフロー（`Login`）
1. メールアドレスで `Account` を検索する。見つからない場合はエラーを返す
2. 入力パスワードのハッシュと保存されたハッシュを比較する。一致しない場合はエラーを返す
3. 認証トークンを発行して返却する

### トークン検証（`VerifyToken` / `GetCurrentUser`）
- 他コンポーネントから呼び出される共通機能。トークンの有効性を検証し、`AccountID` と `AccountType` を返す

---

## 2. プロフィール管理（StudentProfile, CompanyJob）— US-S2, US-C2, US-C3, US-C4

### 学生プロフィールの作成・更新（`CreateOrUpdateProfile`）
1. `VerifyToken` でアカウントを検証する
2. 入力された `BasicInfo`, `SelfIntroduction`, `Skills`, `DesiredConditions` で `StudentProfile` を作成または更新する
3. 更新後のプロフィールを返却する

### 完成度確認（`IsProfileComplete`）
- [business-rules.md](business-rules.md) §1 のルールに基づき、`StudentProfile` レコードの存在有無のみで判定する

### 企業プロフィール・求人管理（`CreateOrUpdateCompanyProfile`, `CreateJobPosting`, `UpdateJobPosting`, `ClosePosting`）
1. `VerifyToken` でアカウントを検証する
2. 企業プロフィールの作成・更新、または求人情報（`JobPosting`）の作成・更新・公開停止（`Status = Closed` への変更）を行う
3. `ClosePosting` 実行後は、[business-rules.md](business-rules.md) §6 の通り、当該求人は検索・レコメンド結果から除外される

---

## 3. 求人発見（JobDiscoveryService: Search × Recommendation）— US-S3, US-S4, US-S5

[services.md](../../../inception/application-design/services.md) で定義した `JobDiscoveryService` のフロー：

1. **検索（`SearchJobs`）**: キーワード・絞り込み条件（業界・職種・勤務地等）に基づき、`Status = Open` の `JobPosting` を検索し、一覧を返す
2. **レコメンド（`GetRecommendedJobs`）**: [business-rules.md](business-rules.md) §4 のロジックに基づき、ログイン中の学生の `StudentProfile` と公開中の `JobPosting` をマッチングし、スコア順におすすめ求人を選出する
3. **統合**: `JobDiscoveryService` は両方の結果を取得し、フロントエンドの「求人を探す」画面向けに統合したレスポンスを返す
4. **求人詳細（`GetJobPosting`）**: US-S5（求人詳細閲覧）に対応。検索結果・おすすめ結果から遷移した求人IDをもとに、`CompanyJob` コンポーネントから詳細情報（企業情報を含む）を取得して返す

---

## 4. 応募提出（ApplicationSubmissionService）— US-S6

[services.md](../../../inception/application-design/services.md) で定義した `ApplicationSubmissionService` の詳細フロー：

1. `VerifyToken` で学生アカウントを検証する
2. `StudentProfile.IsProfileComplete` でプロフィールの完成状態を確認する。未完成の場合はエラーを返し、プロフィール作成を促す
3. `Application.SubmitApplication` を実行する：
   a. [business-rules.md](business-rules.md) §2 の重複応募禁止ルールに基づき、同一 `(StudentID, JobID)` の既存応募がないか確認する。存在する場合はエラーを返す
   b. 新しい `Application` レコードを作成する（初期ステータス = 「応募済み」、`StatusHistory` に初期エントリを記録）
4. `Notification.Publish(NewApplicationReceived, 企業のAccountID, {応募ID, 求人ID, 学生情報の参照})` を呼び出し、企業へ新規応募を通知する
5. 応募結果（作成された `Application`）を返却する

---

## 5. 応募状況の管理・選考ステータス更新（ApplicationStatusUpdateService）— US-S7, US-C5, US-C6, US-C7

### 学生視点（US-S7: 応募状況確認、辞退操作を含む）
1. `Application.GetApplicationsByStudent` で学生本人の応募一覧（求人情報・現在のステータスを含む）を取得する
2. 学生が「辞退」を選択した場合、`UpdateApplicationStatus` を [business-rules.md](business-rules.md) §3 のルールに従って実行する（`ChangedBy = Student`、最終状態でない場合のみ許可）

### 企業視点（US-C5: 応募者一覧、US-C6: 応募者プロフィール閲覧）
1. `Application.GetApplicantsByJob` で特定求人への応募者一覧（学生情報・ステータスを含む）を取得する
2. 必要に応じて `StudentProfile.GetProfile` を呼び出し、応募者の詳細プロフィールを取得する

### 選考ステータス更新（US-C7、`ApplicationStatusUpdateService`）
[services.md](../../../inception/application-design/services.md) で定義したフロー：
1. `VerifyToken` で企業アカウントを検証する
2. `Application.UpdateApplicationStatus` を [business-rules.md](business-rules.md) §3 の状態遷移ルールに従って実行する（`ChangedBy = Company`）。`StatusHistory` に変更記録を追加する
3. `Notification.Publish(ApplicationStatusChanged, 学生のAccountID, {応募ID, 新しいステータス})` を呼び出し、学生へステータス変更を通知する
4. 更新結果を返却する

---

## 6. 通知の管理（Notification）— US-S8

1. **通知発行（`Publish`）**: 他コンポーネント・サービスから呼び出される疎結合インターフェース。[business-rules.md](business-rules.md) §5 で定義したイベント種別に基づき `Notification` レコードを作成する
2. **通知一覧取得（`GetNotifications`）**: 対象ユーザー（`TargetUserID`）の通知一覧を、未読/既読状態とともに新しい順に返す
3. **既読化（`MarkAsRead`）**: 指定された通知を既読状態に更新する

---

## フロー間の関係性まとめ

```
[アカウント登録/ログイン] ──前提── [プロフィール管理] ──前提── [応募提出]
                                        │                        │
                                        ▼                        ▼
                              [求人発見(検索/レコメンド)]   [通知発行: 企業へ]
                                        │                        │
                                        ▼                        ▼
                                 [求人詳細閲覧]          [応募状況管理/ステータス更新]
                                                                  │
                                                                  ▼
                                                          [通知発行: 学生へ]
                                                                  │
                                                                  ▼
                                                            [通知一覧確認]
```

この関係性は [component-dependency.md](../../../inception/application-design/component-dependency.md) のデータフローシナリオ（A: 応募提出、B: ステータス更新、C: 求人発見）と整合しており、本ドキュメントではそれぞれの内部処理ロジックをさらに詳細化したものです。
