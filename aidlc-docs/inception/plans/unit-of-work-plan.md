# ユニット・オブ・ワーク（実装単位）分解計画

**役割**: アプリケーション設計（[application-design.md](../application-design/application-design.md)）で定義したコンポーネント・サービスをもとに、開発・実装を進める単位（ユニット）へと分解します。

---

## コンテキスト分析（アプリケーション設計からの抽出）

[application-design.md](../application-design/application-design.md) では、以下の構成が決定されています：

- **トップレベル構成**: Backend API（Go）／ Frontend Web（Vue）の2大コンポーネント
- **両者の内部構成**: 同じ7つの機能軸（Auth, StudentProfile, CompanyJob, Search, Recommendation, Application, Notification）でミラー構成
- **Backend内の通信**: 同一プロセス内の関数/メソッド呼び出し（モノリシック構成。質問4の回答Cに基づく「将来必要になれば分割を検討する」という方針）
- **Frontend ⇔ Backend間の通信**: HTTP/REST

「ユニット」の定義（rule details より）：
> マイクロサービスの場合は独立してデプロイ可能な単位、モノリスの場合はアプリケーション全体を1ユニットとし、内部を論理モジュールで構成する

この定義と上記の設計判断（バックエンドは同一プロセス内呼び出しのモノリス）を踏まえると、自然な分解候補は「Backend API」「Frontend Web」の**2ユニット構成**（各ユニット内部は7機能軸の論理モジュールで構成）と考えられますが、最終判断のためにいくつか確認させてください。

---

## 計画チェックリスト（承認後に実行する手順）

- [x] Step A: 質問への回答を分析し、曖昧な点があれば追加確認質問を作成する → 全5問とも単一選択肢（A）で明確に回答されており、曖昧さなし。追加確認質問は不要と判断（最終方針: ①Backend API/Frontend Webの2ユニット構成、各ユニット内部は7機能軸の論理モジュールで構成、②ユニット間はシンプルなHTTP/REST依存関係で統合、③チームは少人数で両ユニットを担当する想定、④デプロイ面で特別な考慮は不要、⑤モノレポ構成）
- [x] Step B: `aidlc-docs/inception/application-design/unit-of-work.md` を作成する（ユニット定義・責務・コード構成戦略を含む）→ Backend API（Go）/ Frontend Web（Vue）の2ユニットを定義し、各々を7機能軸の論理モジュールで構成。モノレポ構成のディレクトリ構造を含む
- [x] Step C: `aidlc-docs/inception/application-design/unit-of-work-dependency.md` を作成する（ユニット間依存関係マトリクス）→ Frontend Web → Backend API の一方向HTTP/REST依存を定義。循環依存なし、独立デプロイ可能なシンプルな構成であることを確認
- [x] Step D: `aidlc-docs/inception/application-design/unit-of-work-story-map.md` を作成する（全15ストーリーとユニットの対応表）→ 全15ストーリーを両ユニット・該当モジュールにマッピング
- [x] Step E: ユニット境界・依存関係の妥当性を検証する → 一方向の依存のみで循環依存なし、各ユニットの責務が明確に分離されていることを確認。application-design.mdの設計判断（モノリシックBackend、HTTP/REST境界）と整合
- [x] Step F: 全ストーリーがユニットに割り当てられていることを確認する → 全15ストーリー（Must 12件、Should 3件）が両ユニットの該当モジュールに割り当て済み、未割り当てなしを確認
- [x] Step G: 完了メッセージを提示し、承認を得る

---

## 質問

### Question 1: ユニットの粒度・グルーピング戦略
システムをどのような粒度でユニットに分解するのがよいと思いますか？

> 💡 AIの所感: アプリケーション設計で「Backendは同一プロセス内呼び出しのモノリス」という方針を選択済みのため、選択肢Aが最も一貫性が高いと考えます。ただしご意見があれば別の選択肢も可能です。

A) シンプルに「Backend API」「Frontend Web」の2ユニット構成とし、各ユニット内部を7つの機能軸（Auth, StudentProfile, CompanyJob, Search, Recommendation, Application, Notification）の論理モジュールで構成する（アプリケーション設計の「同一プロセス内呼び出しのモノリス」という方針と一貫性が高い）（推奨）
B) Backendをさらに機能領域ごとに複数の独立したユニット（サービス）に分割する（例: 認証サービス、求人管理サービス等）— 将来のマイクロサービス化を見据えた構成
C) ペルソナ軸（学生向け機能群、企業向け機能群）でユニットを分割する
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 2: ユニット間の依存関係・統合方法
ユニット間（特にBackendとFrontend間）の依存関係や統合方法について、設計上特に考慮すべき点はありますか？

A) 特になし。アプリケーション設計で決定した通り、Frontend→BackendはHTTP/REST経由のシンプルな依存関係で問題ない
B) API契約（リクエスト/レスポンスの形式）を先に固めてから両ユニットを並行開発できるようにしたい
C) Backend側の各機能モジュール（7軸）の開発順序に依存関係がある（例: Authを最初に作る必要がある等）ため、それを明示してほしい
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 3: チーム体制・オーナーシップ
このプロジェクトのチーム体制について教えてください（ユニット境界の決定に影響します）。

A) 一人（または少人数）でBackend・Frontend両方を担当する想定（チーム分割を考慮した設計は不要）
B) Backend担当チームとFrontend担当チームに分かれる想定（明確なユニット境界とインターフェース定義が重要）
C) 機能領域ごとに担当が分かれる想定（よりきめ細かいユニット分割が望ましい）
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 4: 技術的考慮事項（デプロイ・スケーラビリティ）
デプロイメントやスケーラビリティについて、ユニット分解に影響する要件はありますか？

A) 特になし。Backend・Frontendをそれぞれ独立してデプロイできれば十分（MVPとして一般的な構成）
B) 将来的に特定の機能領域（例: 検索・レコメンド）だけを独立してスケールさせる可能性があるため、その点を考慮した構成にしたい
C) まだ決まっていない／分からない
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 5: コード構成戦略（Greenfieldプロジェクト）
リポジトリ構成・ディレクトリ構造について、希望はありますか？

A) モノレポ構成（1つのリポジトリ内にBackendとFrontendを配置。例: `/backend`, `/frontend`）— シンプルで管理しやすい
B) ポリレポ構成（Backend用・Frontend用に別リポジトリを用意）— チームが分かれる場合に独立性が高い
C) シンプルな構成にまかせる（AIにMVPとして適切な構成を提案してほしい）
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

## 記入方法
各質問の `[Answer]:` の後に選択肢の記号を記入してください。当てはまる選択肢が無い場合は「Other」を選び、自由記述で説明してください。すべて回答後、完了をお知らせください。
