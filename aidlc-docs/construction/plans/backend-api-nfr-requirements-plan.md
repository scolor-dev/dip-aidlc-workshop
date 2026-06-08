# NFR Requirements 計画 — Backend API（Unit 1）

**役割**: Backend API ユニットの非機能要件（スケーラビリティ、性能、可用性、セキュリティ、保守性等）を評価し、技術スタックの詳細を決定します。

---

## コンテキスト分析（Functional Designからの抽出）

[functional-design](../backend-api/functional-design/) で定義した内容から、本ユニットの主な特性は以下の通りです：

- **データの永続化が必要なエンティティ**: Account, StudentProfile, CompanyProfile, JobPosting, Application（ステータス履歴含む）, Notification の6種類
- **検索・マッチング処理**: `SearchJobs`（条件検索）、`GetRecommendedJobs`（属性＋テキスト/スキルマッチングを伴うレコメンド）
- **複数コンポーネントにまたがるユースケース**: 応募提出、ステータス更新（通知発行を伴う）
- **認証**: メールアドレス＋パスワードによる認証（要件定義書 §5.2）
- **拡張性への配慮点**: レコメンドのスコアリングロジック、通知イベント種別は将来拡張しやすい構造として設計済み

要件定義書（[requirements.md](../../inception/requirements/requirements.md)）では、想定スケールは未確定、Webのみ対応、技術スタックはBackend=Go/Frontend=Vueと既に決定されています。本ステージでは、これを踏まえてDB選定・PBTフレームワーク選定などの詳細な技術スタック決定と、スケーラビリティ・性能・可用性・セキュリティ等のNFRを明確化します。

> **注記（PBT拡張）**: Property-Based Testing拡張（Partial適用：PBT-02, 03, 07, 08, 09がブロッキング）に基づき、本ステージでは特に **PBT-09（フレームワーク選定）** として、Go言語向けのPBTフレームワークを選定し技術スタック決定に含める必要があります（質問6で確認）。

---

## 計画チェックリスト（承認後に実行する手順）

- [x] Step A: 質問への回答を分析し、曖昧な点があれば追加確認質問を作成する → Q7「A 速度重視」の解釈について確認質問を作成し、「開発・運用のスピード優先（保守性要件は軽量に済ませる）」という意味であることを確認済み。最終方針: ①小規模MVP想定でシンプルな構成、②性能面で厳密な目標値なし、③特別な高可用性構成は不要、④一般的なセキュリティベストプラクティスで十分、⑤PostgreSQL採用、⑥PBTフレームワーク選定はAIに一任、⑦保守性要件は一般的ベストプラクティスを軽量に運用し開発スピードを優先
- [x] Step B: `aidlc-docs/construction/backend-api/nfr-requirements/nfr-requirements.md` を作成する（スケーラビリティ・性能・可用性・セキュリティ・信頼性・保守性の要件）→ 7カテゴリ（スケーラビリティ、性能、可用性、セキュリティ、信頼性、保守性、ユーザビリティ）の要件を定義
- [x] Step C: `aidlc-docs/construction/backend-api/nfr-requirements/tech-stack-decisions.md` を作成する（DB、Webフレームワーク、PBTフレームワーク等の技術選定と根拠）→ PostgreSQL, net/http+chi, bcrypt+JWT, rapid（PBT）, log/slog 等を選定し根拠を記録
- [x] Step D: PBTコンプライアンスサマリーを作成する（PBT-09のフレームワーク選定が完了していることを確認）→ PBT-09（フレームワーク選定）はCOMPLIANT（rapidを選定・tech-stack-decisions.mdに記録）であることを確認。完了メッセージの「PBT Compliance」セクションに記載する
- [x] Step E: 完了メッセージを提示し、承認を得る

---

## 質問

### Question 1: スケーラビリティ要件（想定負荷・成長パターン）
要件定義書では「想定スケールは未確定」とされていますが、初期リリース〜成長期にかけて、どの程度の規模を想定しておくのがよいと思いますか？

A) MVPとして、小規模（同時利用ユーザー数が数十〜数百人程度）を想定したシンプルな構成で十分。スケールが必要になった時点で見直す
B) 将来的に大学単位・地域単位での展開を見据え、ある程度の成長（同時利用ユーザー数が数千人規模）に耐えられる構成を意識しておきたい
C) 具体的な数値は分からないが、「スケールアウトしやすい構成」を選んでおいてほしい
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 2: 性能要件（レスポンスタイム）
検索・レコメンド・応募などの主要機能について、レスポンスタイムの目標はありますか？

A) 特に厳密な目標はない。一般的なWebアプリケーションとして「ストレスなく使える」程度（数百ミリ秒〜数秒程度）で問題ない
B) 検索・レコメンドのような一覧表示系は1秒以内に結果を返したい
C) 具体的な目標値は決めていない。AIに妥当な目安を設定してほしい
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 3: 可用性要件（稼働率・障害対応）
稼働率や障害発生時の対応について、想定はありますか？

A) MVPとして、特別な高可用性構成は不要（一般的なWebサービス並みの可用性で十分。障害時は手動対応で問題ない）
B) 学生・企業の双方が日常的に使うことを想定し、ある程度の稼働率（例: 99%程度）を目指したい
C) まだ決まっていない／分からない
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 4: セキュリティ要件（データ保護・認証まわり）
Security Baseline拡張は無効化されていますが、認証情報や個人情報（学生のプロフィール、企業情報等）の取り扱いについて、最低限考慮しておきたい点はありますか？

A) 一般的なベストプラクティス（パスワードのハッシュ化、HTTPS通信、認証トークンの適切な管理等）を満たしていれば十分
B) 上記に加えて、学生の個人情報（自己紹介、スキル等）の取り扱いについて特に配慮したい
C) 特になし。基本的な認証機能が動作すれば良い（MVPとしてシンプルに進めたい）
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 5: データベース選定
データの永続化に使用するデータベースについて、希望はありますか？

A) PostgreSQL（リレーショナルDB。Goとの親和性が高く、本プロジェクトのデータ構造（学生・企業・求人・応募等の関係性）にも適している）
B) MySQL（リレーショナルDB。広く使われており実績が豊富）
C) シンプルな構成にまかせる（AIにMVPとして適切なDBを提案してほしい）
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 6: テストフレームワーク選定（PBT拡張: PBT-09 框架選定 / ブロッキング要件）
Property-Based Testing拡張（Partial適用）の要件として、Go言語向けのPBTフレームワークを選定する必要があります。希望はありますか？

A) `rapid`（Go向けの軽量でイディオマティックなPBTフレームワーク。AIのおすすめ）
B) `gopter`（より高機能だが学習コストがやや高いPBTフレームワーク）
C) フレームワーク選定はAIに任せる
X) Other (please describe after [Answer]: tag below)

[Answer]: C

---

### Question 7: 保守性・運用要件（テスト・監視・ドキュメント）
コード品質、テスト、監視、ドキュメントについて、特に重視したい点はありますか？

A) 一般的なベストプラクティス（ユニットテスト、基本的なログ出力、READMEレベルのドキュメント）で十分
B) 上記に加えて、API仕様書（OpenAPI/Swagger等）の整備も重視したい
C) 特になし。AIに妥当な水準を設定してほしい
X) Other (please describe after [Answer]: tag below)

[Answer]: A 速度重視

---

## 記入方法
各質問の `[Answer]:` の後に選択肢の記号を記入してください。当てはまる選択肢が無い場合は「Other」を選び、自由記述で説明してください。すべて回答後、完了をお知らせください。
