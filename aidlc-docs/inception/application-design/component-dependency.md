# コンポーネント依存関係・通信パターン

## 依存関係マトリクス（Backend API 内部）

`✓` = 依存あり（呼び出し元 → 呼び出し先の方向）

| 呼び出し元 \ 呼び出し先 | Auth | StudentProfile | CompanyJob | Search | Recommendation | Application | Notification |
|---|---|---|---|---|---|---|---|
| **Auth** | - | | | | | | |
| **StudentProfile** | ✓ (アカウント検証) | - | | | | | |
| **CompanyJob** | ✓ (アカウント検証) | | - | | | | |
| **Search** | | | ✓ (求人データ参照) | - | | | |
| **Recommendation** | | ✓ (プロフィール参照) | ✓ (求人データ参照) | | - | | |
| **Application** | ✓ (アカウント検証) | ✓ (プロフィール完成度確認) | ✓ (求人情報参照) | | | - | ✓ (通知発行) |
| **Notification** | | | | | | | - |

> **読み方**: 例えば「Application」行は、応募処理の中で Auth（アカウント検証）、StudentProfile（プロフィール完成度確認）、CompanyJob（求人情報の参照）、Notification（通知発行）に依存していることを示します。

## ユースケースサービス経由の依存関係

[services.md](services.md) で定義したユースケースサービスは、以下のように複数コンポーネントを束ねます：

| ユースケースサービス | 連携するコンポーネント（呼び出し順） |
|---|---|
| ApplicationSubmissionService | StudentProfile → Application → Notification |
| ApplicationStatusUpdateService | Application → Notification |
| JobDiscoveryService | Search ＋ Recommendation（並行して結果取得し統合） |

---

## 通信パターン

### 1. Backend内コンポーネント間
- **方式**: 同一プロセス内の関数/メソッド呼び出し（Goのパッケージ間呼び出し）。質問4の回答（C: まずはシンプルに同一プロセス内の呼び出し）に基づく
- **例外的な疎結合パターン**: Notificationコンポーネントへの呼び出しのみ、`Notification.Publish(eventType, targetUserID, context)` という小さなインターフェースを介して行います。呼び出し元は配信方法の詳細を知る必要がなく、将来的に配信方式（メール送信、プッシュ通知等）を追加・変更してもインターフェースを変えずに済みます

### 2. フロントエンド ⇔ バックエンドAPI間
- **方式**: HTTP/REST形式のAPI通信（Vueフロントエンド → Go バックエンドAPI）
- 各フィーチャーモジュール（[components.md](components.md) のFrontend Web内部フィーチャー参照）は、対応するバックエンドコンポーネントのAPIエンドポイントを呼び出します
- 詳細なAPIエンドポイント設計（パス、リクエスト/レスポンス形式等）はCONSTRUCTION フェーズの Functional Design / Infrastructure Design で定義します

---

## データフロー概要（主要シナリオ）

### シナリオA: 学生が求人に応募する（US-S6 / ApplicationSubmissionService）
```
[Frontend: Application機能] 
    → (HTTP) [Backend Handler: 応募エンドポイント]
        → [ApplicationSubmissionService]
            → StudentProfile.IsProfileComplete（プロフィール確認）
            → Application.SubmitApplication（応募記録の作成・重複チェック）
            → Notification.Publish（企業への新規応募通知を発行）
        ← 応募結果を返却
    ← (HTTP レスポンス) 応募完了画面へ
```

### シナリオB: 企業が選考ステータスを更新する（US-C7 / ApplicationStatusUpdateService）
```
[Frontend: CompanyJob/Application機能]
    → (HTTP) [Backend Handler: ステータス更新エンドポイント]
        → [ApplicationStatusUpdateService]
            → Application.UpdateApplicationStatus（ステータス更新・履歴記録）
            → Notification.Publish（学生へのステータス変更通知を発行）
        ← 更新結果を返却
    ← (HTTP レスポンス) 更新完了表示
```

### シナリオC: 学生が求人を探す（US-S3, US-S4 / JobDiscoveryService）
```
[Frontend: Search/Recommendation機能（求人発見画面）]
    → (HTTP) [Backend Handler: 求人発見エンドポイント]
        → [JobDiscoveryService]
            → Search.SearchJobs（条件に基づく検索結果取得）
            → Recommendation.GetRecommendedJobs（プロフィールに基づくおすすめ取得）
        ← 検索結果＋おすすめ求人を統合して返却
    ← (HTTP レスポンス) 求人一覧・おすすめ表示
```
