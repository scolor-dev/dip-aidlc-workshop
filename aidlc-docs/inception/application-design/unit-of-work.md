# ユニット・オブ・ワーク（実装単位）定義

承認済みの [unit-of-work-plan.md](../plans/unit-of-work-plan.md) の回答（Q1=A, Q2=A, Q3=A, Q4=A, Q5=A）に基づき、システムを以下の **2つのユニット** に分解します。

---

## ユニット一覧

### ユニット1: Backend API
- **用語区分**: Service（独立してデプロイ可能な単位）
- **技術スタック**: Go
- **責務**: 学生・企業向けの業務ロジック、データ永続化、HTTP/REST APIの提供
- **内部構成（論理モジュール）**: [application-design.md](application-design.md) で定義した7つの機能軸をそのまま論理モジュールとして内包します
  1. Auth（認証・アカウント管理）
  2. StudentProfile（学生プロフィール管理）
  3. CompanyJob（企業・求人管理）
  4. Search（求人検索）
  5. Recommendation（レコメンド）
  6. Application（応募管理）
  7. Notification（通知）
- **内部の連携方式**: 同一プロセス内の関数/メソッド呼び出し（モノリス構成。[services.md](services.md) のレイヤー構成・オーケストレーション方針に従う）
- **対外インターフェース**: HTTP/REST API（Frontend Webから呼び出される）
- **対応ペルソナ**: S1, S2, C1, C2（全ペルソナの業務ロジックを担う）

### ユニット2: Frontend Web
- **用語区分**: Service（独立してデプロイ可能な単位）
- **技術スタック**: Vue
- **責務**: 学生・企業向けのブラウザUI提供、Backend APIの呼び出しと結果表示
- **内部構成（論理モジュール）**: Backend と同じ7つの機能軸でミラー構成されたフィーチャーモジュール
  1. Auth（登録・ログイン画面）
  2. StudentProfile（プロフィール作成・編集画面）
  3. CompanyJob（企業プロフィール管理・求人登録/編集画面）
  4. Search（求人検索・一覧・詳細画面）
  5. Recommendation（おすすめ求人表示。Search画面に統合表示）
  6. Application（応募確認・応募状況一覧・応募者管理画面）
  7. Notification（通知一覧・バッジ表示）
- **内部の連携方式**: 各フィーチャーモジュールは対応するBackend APIエンドポイントをHTTP/REST経由で呼び出す
- **対外インターフェース**: ブラウザUI（学生・企業ユーザーが直接利用）、Backend APIへのHTTPクライアント
- **対応ペルソナ**: S1, S2, C1, C2（全ペルソナが利用するUI層）

---

## ユニット分解の根拠（質問回答に基づく決定事項）

| 観点 | 決定事項 | 根拠 |
|---|---|---|
| 粒度・グルーピング戦略（Q1=A） | Backend / Frontend の2ユニット構成。各ユニット内部は7機能軸の論理モジュールで構成 | アプリケーション設計で「Backendは同一プロセス内呼び出しのモノリス」という方針が決定済みであり、ユニット定義における「モノリスの場合はアプリケーション全体を1ユニットとし、内部を論理モジュールで構成する」という考え方と一致するため |
| ユニット間の依存・統合方法（Q2=A） | 特別な配慮は不要。Frontend → Backend はシンプルなHTTP/REST依存関係とする | アプリケーション設計の通信パターン決定をそのまま踏襲して問題ないとの回答 |
| チーム体制（Q3=A） | 少人数（一人を含む）でBackend・Frontend両方を担当する想定。チーム分割を前提としたユニット境界の細分化は不要 | チームを跨いだ調整コストを考慮する必要がないため、2ユニット構成のシンプルさを優先できる |
| 技術的考慮事項（Q4=A） | 特別なスケーラビリティ・デプロイ要件なし。両ユニットを独立してデプロイできれば十分 | MVP段階では一般的な構成で問題ないとの回答。将来的に特定機能の独立スケーリングが必要になった場合は、その時点でユニットの再分割を検討する |
| コード構成戦略（Q5=A） | モノレポ構成を採用 | シンプルで管理しやすく、少人数チームでの開発に適しているため |

---

## コード構成戦略（Greenfieldプロジェクト）

モノレポ構成を採用し、ワークスペースルート直下に以下のディレクトリ構造を設けます（アプリケーションコードは必ずワークスペースルートに配置し、`aidlc-docs/` 配下には置きません）。

```
<WORKSPACE-ROOT>/
├── backend/                  # Backend API（Go）
│   ├── cmd/                  # エントリーポイント
│   ├── internal/
│   │   ├── auth/             # Authモジュール
│   │   ├── studentprofile/   # StudentProfileモジュール
│   │   ├── companyjob/       # CompanyJobモジュール
│   │   ├── search/           # Searchモジュール
│   │   ├── recommendation/   # Recommendationモジュール
│   │   ├── application/      # Applicationモジュール
│   │   ├── notification/     # Notificationモジュール
│   │   └── ...               # ハンドラー層・サービス層・データアクセス層など
│   └── go.mod
│
├── frontend/                 # Frontend Web（Vue）
│   ├── src/
│   │   ├── features/
│   │   │   ├── auth/
│   │   │   ├── studentprofile/
│   │   │   ├── companyjob/
│   │   │   ├── search/
│   │   │   ├── recommendation/
│   │   │   ├── application/
│   │   │   └── notification/
│   │   └── ...
│   └── package.json
│
└── aidlc-docs/               # ドキュメント専用（既存）
```

> 補足: 上記のディレクトリ構造は概略であり、各ユニットの詳細な内部構成（パッケージ分割、ファイル配置の規約等）は CONSTRUCTION フェーズの Code Generation ステージで具体化します。

---

## 全ストーリーの割り当て確認

[stories.md](../user-stories/stories.md) の全15ストーリーは、いずれも「学生・企業向けの機能をBackendが提供し、Frontendがそれをユーザーに提示する」という構造を持つため、**両ユニットにまたがって実現されます**（詳細な対応関係は [unit-of-work-story-map.md](unit-of-work-story-map.md) を参照）。すべてのストーリーがどちらかのユニット、または両方のユニットに明確に割り当てられていることを確認済みです。
