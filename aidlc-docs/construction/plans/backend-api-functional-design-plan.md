# Functional Design 計画 — Backend API（Unit 1）

**役割**: ソフトウェアアーキテクトとして、Backend API ユニットの詳細な業務ロジック・ドメインモデル・業務ルールを設計します（技術非依存。インフラ的関心事はNFR Design / Infrastructure Designで扱います）。

---

## ユニットコンテキスト分析

[unit-of-work.md](../../inception/application-design/unit-of-work.md) より、Backend API ユニット（Go）は以下の7つの論理モジュールで構成されます:
Auth, StudentProfile, CompanyJob, Search, Recommendation, Application, Notification

[unit-of-work-story-map.md](../../inception/application-design/unit-of-work-story-map.md) より、本ユニットが対応する全ストーリー:
- 学生向け: US-S1（アカウント）, US-S2（プロフィール）, US-S3（検索）, US-S4（レコメンド）, US-S5（求人詳細）, US-S6（応募）, US-S7（応募状況確認）, US-S8（通知確認）
- 企業向け: US-C1（アカウント）, US-C2（企業プロフィール）, US-C3（求人登録）, US-C4（求人編集・公開停止）, US-C5（応募者一覧）, US-C6（応募者プロフィール）, US-C7（選考ステータス更新）

[component-methods.md](../../inception/application-design/component-methods.md) で定義した高レベルのメソッドシグネチャをベースに、詳細な業務ルール・ドメインモデル・処理フローを定義します。

---

## 計画チェックリスト（承認後に実行する手順）

- [x] Step A: 質問への回答を分析し、曖昧な点があれば追加確認質問を作成する → 全6問とも明確な単一選択肢で回答されており、曖昧さなし。追加確認質問は不要と判断（最終方針: ①標準的なエンティティ構成をAI設計に一任、②プロフィール完成度は「保存されていれば完成」とするシンプルな基準、③応募ステータスは標準的な一方向フロー＋学生主体の「辞退」を追加、④レコメンドは自己紹介・スキル情報も加味する高度なロジック、⑤重複応募の禁止のみを標準制御として実装、⑥通知イベント種別は列挙型による拡張しやすい設計をAIに一任）
- [x] Step B: `aidlc-docs/construction/backend-api/functional-design/business-logic-model.md` を作成する（主要業務フロー・処理ロジック）→ Auth, Profile管理, 求人発見, 応募提出, 応募状況管理/ステータス更新, 通知管理の6フローを詳細化
- [x] Step C: `aidlc-docs/construction/backend-api/functional-design/business-rules.md` を作成する（バリデーションルール・制約・ポリシー）→ プロフィール完成度、重複応募禁止、ステータスライフサイクル、レコメンドロジック、通知イベント種別、共通バリデーションの6ルールセットを定義
- [x] Step D: `aidlc-docs/construction/backend-api/functional-design/domain-entities.md` を作成する（ドメインエンティティ・関係性・属性）→ Account, StudentProfile, CompanyProfile, JobPosting, Application(+StatusChangeRecord), Notificationの6エンティティと関連図を定義
- [x] Step E: 完了メッセージを提示し、承認を得る

---

## 質問

### Question 1: ドメインエンティティと関係性
学生・企業・求人・応募・通知などのドメインエンティティについて、特に押さえておくべき関係性やデータ構造のポイントはありますか？

A) 標準的な構造で問題ない（学生1人＝プロフィール1件、企業1社＝求人複数件、応募は学生×求人の組み合わせで一意、通知は対象ユーザーに紐づく、という一般的なモデルでAIに設計を任せたい）
B) 学生は複数の応募を持てるが「同じ求人への重複応募は禁止」という制約を厳密にモデル化してほしい
C) その他、特定のエンティティ関係について特別な考慮が必要（自由記述でご説明ください）
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 2: プロフィール完成度の判定基準
[component-methods.md](../../inception/application-design/component-methods.md) の `IsProfileComplete` は応募・レコメンドの前提条件として使われますが、「プロフィールが完成している」とはどのような状態を指しますか？

A) 必須項目（基本情報・自己紹介・スキル・希望条件など）がすべて入力されていれば完成とみなす、という一般的な基準でAIに設計を任せたい
B) 特定の項目（例: 自己紹介と希望条件のみ）が入力されていれば十分（それ以外は任意）
C) 厳密な判定は不要。プロフィールが1件でも保存されていれば「完成」とみなしてよい（MVPとしてはシンプルに済ませたい）
X) Other (please describe after [Answer]: tag below)

[Answer]: C

---

### Question 3: 応募（Application）のステータスライフサイクル
US-S7（応募状況確認）・US-C7（選考ステータス更新）に関連し、応募のステータスはどのような状態遷移を持つべきだと思いますか？

A) シンプルな一方向の流れ（例: 応募済み → 選考中 → 内定 / 不採用）。AIに標準的な状態遷移を設計してほしい
B) 上記に加えて「辞退」など、学生側が主体的に行うステータス変更も含めたい
C) ステータスの種類や遷移ルールについて、特定の希望がある（自由記述でご説明ください）
X) Other (please describe after [Answer]: tag below)

[Answer]: B

---

### Question 4: レコメンドロジックの設計方針
US-S4（おすすめ求人の表示）について、`GetRecommendedJobs` のレコメンドロジックはどの程度の精緻さを想定していますか？

A) MVPとしてシンプルなルールベース（例: 学生の希望条件＝業界・職種・勤務地と求人情報の一致度でスコアリングし上位を表示）で十分
B) プロフィールの自己紹介やスキル情報も加味した、もう少し高度なマッチングロジックを期待する
C) ロジックの中身はAIに任せ、後から調整しやすい設計（スコアリング要素を差し替え可能な構造）にしてほしい
X) Other (please describe after [Answer]: tag below)

[Answer]: B

---

### Question 5: 重複応募・エラーハンドリングの扱い
US-S6（求人への応募）に関連し、重複応募の検出やエラー発生時の挙動について、特に考慮すべき点はありますか？

A) 同じ学生が同じ求人に複数回応募できないようにする（重複応募はエラーとして拒否）という標準的な制御で問題ない
B) 求人が募集終了（ClosePosting済み）になっている場合は応募できないようにする、という制約も追加したい
C) 上記両方とも考慮してほしい（重複応募の禁止 ＋ 募集終了求人への応募禁止）
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

### Question 6: 通知（Notification）のイベント種別とトリガー
[services.md](../../inception/application-design/services.md) で定義した `Notification.Publish` について、どのようなイベントで通知を発行すべきだと思いますか？

A) 「新規応募があった（企業向け）」「選考ステータスが変更された（学生向け）」の2種類で十分（services.mdで既に整理済みの内容に沿う）
B) 上記に加えて、他のイベント（例: 求人の公開停止、おすすめ求人の更新等）でも通知を出したい
C) 通知の種類はAIに任せ、後から拡張しやすい設計（イベント種別を列挙型として管理し、追加が容易な構造）にしてほしい
X) Other (please describe after [Answer]: tag below)

[Answer]: C

---

## 記入方法
各質問の `[Answer]:` の後に選択肢の記号を記入してください。当てはまる選択肢が無い場合は「Other」を選び、自由記述で説明してください。すべて回答後、完了をお知らせください。
