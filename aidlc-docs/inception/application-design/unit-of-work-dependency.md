# ユニット間依存関係マトリクス

## 依存関係マトリクス

`✓` = 依存あり（呼び出し元 → 呼び出し先の方向）

| 呼び出し元 \ 呼び出し先 | Backend API | Frontend Web |
|---|---|---|
| **Backend API** | - （内部はモノリスとして同一プロセス内で連携。詳細は [component-dependency.md](component-dependency.md) 参照） | なし |
| **Frontend Web** | ✓ （HTTP/REST経由でAPIを呼び出す） | - （内部は7つのフィーチャーモジュールで構成。モジュール間の詳細な連携はFunctional Designで定義） |

> **読み方**: Frontend Web ユニットは Backend API ユニットに依存し、HTTP/REST経由で全7機能のAPIエンドポイントを呼び出します。Backend API ユニットは Frontend Web ユニットに依存しません（一方向の依存関係）。

---

## 依存関係の特徴

- **方向性**: Frontend Web → Backend API の一方向のみ。循環依存はありません
- **結合度**: ユニット間は HTTP/REST という標準化されたインターフェースを介して疎結合に連携します（[component-dependency.md](component-dependency.md) の通信パターンを踏襲）
- **独立デプロイ可能性**: 両ユニットはそれぞれ独立してビルド・デプロイ可能です（質問4の回答Aに基づく。MVP段階では特別なスケーラビリティ要件はないため、シンプルな独立デプロイ構成で十分）
- **API契約**: Frontend Web は Backend API が提供するエンドポイント（[component-methods.md](component-methods.md) のメソッド定義に対応）を介してのみ Backend と連携します。詳細なAPIエンドポイント仕様（パス、リクエスト/レスポンス形式等）は CONSTRUCTION フェーズの Functional Design / Infrastructure Design で定義します

---

## ユニット内部の依存関係（参考）

各ユニット内部の論理モジュール間の依存関係は、[unit-of-work.md](unit-of-work.md) で定義した7機能軸の構成に従い、以下の既存ドキュメントに準じます：

- **Backend API 内部**: [component-dependency.md](component-dependency.md) の依存関係マトリクス（Auth, StudentProfile, CompanyJob, Search, Recommendation, Application, Notification 間の呼び出し関係）をそのまま論理モジュール間の依存関係として適用します
- **Frontend Web 内部**: 各フィーチャーモジュールは基本的に対応するBackend APIモジュールを呼び出すのみで、フィーチャーモジュール間の直接的な依存は最小限です（例外: Search画面にRecommendationの結果を統合表示する等、UI上の統合は [components.md](components.md) の補足を参照）

---

## ユニット分解による依存関係への影響

2ユニット構成（Backend API / Frontend Web）を採用したことで、依存関係は非常にシンプルになっています：

- ユニット間の依存は1方向・1種類（HTTP/REST）のみ
- チームが分かれる場合（将来的に発生した場合）も、API契約さえ明確にしておけば両ユニットを並行開発できる構成です（質問2の回答Aで「特別な配慮は不要」とされた通り、現時点ではこれ以上の取り決めは不要と判断します）
