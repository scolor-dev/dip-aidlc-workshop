# アプリケーション設計（統合ドキュメント）: 学生向けインターンマッチングアプリ

本ドキュメントは、Application Design ステージで作成した4つの設計成果物を統合したサマリーです。詳細は各ドキュメントを参照してください。

- [components.md](components.md) — コンポーネント定義
- [component-methods.md](component-methods.md) — コンポーネント別メソッド定義
- [services.md](services.md) — サービス層定義・オーケストレーションパターン
- [component-dependency.md](component-dependency.md) — 依存関係・通信パターン・データフロー

---

## 1. 全体構成

システムを以下の2つの大コンポーネントに分割し、それぞれの内部を**同じ7つの機能軸**で構成することで、バックエンドとフロントエンドの対応関係を明確にしています。

| 大コンポーネント | 技術スタック | 役割 |
|---|---|---|
| Backend API | Go | 業務ロジック・データ管理・APIの提供 |
| Frontend Web | Vue | 学生・企業向けUI、Backend APIの呼び出し |

### 7つの機能軸（コンポーネント / フィーチャー）
1. **Auth** — 認証・アカウント管理
2. **StudentProfile** — 学生プロフィール管理
3. **CompanyJob** — 企業・求人管理
4. **Search** — 求人検索
5. **Recommendation** — レコメンド（求人検索とは独立したコンポーネントとして分離し、将来のアルゴリズム拡張に備える）
6. **Application** — 応募管理
7. **Notification** — 通知（疎結合なパブリッシュ用インターフェースを持つ）

---

## 2. アーキテクチャスタイル・レイヤー構成

過度な抽象化を避けたシンプルなレイヤー構成を採用します：

```
[ハンドラー層] → [サービス／ユースケース層] → [コンポーネント（ドメインロジック）層] → [データアクセス層]
```

- ハンドラー層: HTTPリクエストの受付・レスポンス整形
- サービス／ユースケース層: 複数コンポーネントにまたがる主要フローの調整（ApplicationSubmissionService, ApplicationStatusUpdateService, JobDiscoveryService）
- コンポーネント層: 7つの機能別ドメインロジック
- データアクセス層: 永続化（DB選定はNFR Requirementsで決定）

## 3. オーケストレーション方針（ハイブリッド）

- **基本方針**: コンポーネント間は直接メソッド呼び出しで連携するシンプルな構成（MVPとしての実装速度を優先）
- **例外**: 通知（Notification）に関わる連動処理のみ、`Notification.Publish(eventType, targetUserID, context)` という小さなパブリッシュ用インターフェースを介した疎結合構造とし、将来的な配信方式の拡張に備える

## 4. 通信パターン

| 通信経路 | 方式 |
|---|---|
| Backend内コンポーネント間 | 同一プロセス内の関数/メソッド呼び出し（Goパッケージ間） |
| Frontend ⇔ Backend API | HTTP/REST |

## 5. 主要ユースケース（複数コンポーネント連携）

| ユースケースサービス | 連携コンポーネント | 対応ストーリー |
|---|---|---|
| ApplicationSubmissionService | StudentProfile → Application → Notification | US-S6 |
| ApplicationStatusUpdateService | Application → Notification | US-C7, US-S8 |
| JobDiscoveryService | Search ＋ Recommendation | US-S3, US-S4 |

その他の単一コンポーネントで完結するフロー（アカウント登録、プロフィール編集、求人登録等）は、ハンドラー層から各コンポーネントを直接呼び出します。

## 6. 設計判断のまとめ（質問への回答に基づく決定事項）

| 設計観点 | 決定事項 |
|---|---|
| コンポーネント分割 | バックエンド/フロントエンドの2階層構成。両者とも同じ7つの機能軸でミラー構成 |
| 検索とレコメンド | 別コンポーネントとして分離（将来のアルゴリズム拡張に備える） |
| サービス層オーケストレーション | ハイブリッド（基本は直接呼び出し、通知のみ疎結合なパブリッシュ構造） |
| コンポーネント間通信 | 同一プロセス内呼び出し（Backend内）／ HTTP（Frontend ⇔ Backend） |
| アーキテクチャスタイル | シンプルなレイヤード構成（過度な抽象化を避ける） |

## 7. 要件・ストーリーとのトレーサビリティ

全15件のユーザーストーリー（[stories.md](../user-stories/stories.md)）が、上記7コンポーネントのいずれかに対応していることを確認しました：

| コンポーネント | 対応ストーリー |
|---|---|
| Auth | US-S1, US-C1 |
| StudentProfile | US-S2 |
| CompanyJob | US-C2, US-C3, US-C4, US-S5（求人詳細閲覧時に参照） |
| Search | US-S3 |
| Recommendation | US-S4 |
| Application | US-S6, US-S7, US-C5, US-C6, US-C7 |
| Notification | US-S8（およびApplicationの通知連携） |

要件定義書（[requirements.md](../requirements/requirements.md)）§4.1のMVP機能はすべて、いずれかのコンポーネントに割り当てられており、§4.2のスコープ外機能（メッセージ機能等）は本設計に含まれていないことを確認済みです。

## 8. 次のステージへの引き継ぎ事項

- **Units Generation**: 上記7コンポーネント（Backend）とそれに対応するフィーチャー（Frontend）を、実装単位（ユニット）にどう束ねるかを決定します（例: Backend全体を1ユニット、Frontend全体を1ユニットとする案や、機能領域ごとに分割する案などが考えられます）
- **Functional Design（per-unit）**: 各コンポーネントのデータモデル（User/Student/Company/JobPosting/Application/Notification等）、マッチング/レコメンドのロジック、ステータスのライフサイクルなど、詳細な業務ルールを設計します。PBT拡張（Partial適用）に基づき、テスト対象プロパティの識別もここで行います
- **NFR Requirements / Design / Infrastructure Design**: データベース選定、PBTフレームワーク選定（Go向け）、認証方式の詳細、ホスティング構成等を決定します
