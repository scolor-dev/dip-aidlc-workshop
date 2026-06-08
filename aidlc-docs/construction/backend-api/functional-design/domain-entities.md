# ドメインエンティティ定義 — Backend API

質問1（回答A: 標準的な構造でAIに設計を一任）に基づき、標準的かつシンプルなドメインモデルを定義します。型名・属性名は概念的なものであり、実装時にGoの命名慣習（構造体名、JSONタグ等）に合わせて調整します。

---

## エンティティ一覧

### 1. Account（アカウント）
学生・企業共通のログインアカウント。

| 属性 | 型（概念） | 説明 |
|---|---|---|
| ID | ID | 一意識別子 |
| AccountType | Enum（Student / Company） | アカウント種別 |
| Email | String | ログイン用メールアドレス（一意） |
| PasswordHash | String | ハッシュ化されたパスワード |
| CreatedAt | DateTime | 登録日時 |

**関連**: 1つの Account は、種別に応じて1件の StudentProfile または CompanyProfile を持つ（1:1）

---

### 2. StudentProfile（学生プロフィール）
US-S2 に対応。学生の自己紹介・スキル・希望条件を保持する。

| 属性 | 型（概念） | 説明 |
|---|---|---|
| ID | ID | 一意識別子 |
| AccountID | ID | 紐づく Account（学生） |
| BasicInfo | Object | 氏名・大学・学年などの基本情報 |
| SelfIntroduction | Text | 自己紹介文（質問4のレコメンドロジックで参照） |
| Skills | List\<String\> | スキル・経験のリスト（質問4のレコメンドロジックで参照） |
| DesiredConditions | Object | 希望条件（業界、職種、勤務地等） |
| UpdatedAt | DateTime | 最終更新日時 |

**関連**: 1つの Account（学生）に対して1件（1:1）。Application・Recommendation から参照される

---

### 3. CompanyProfile（企業プロフィール）
US-C2 に対応。企業の事業内容・社風・規模を保持する。

| 属性 | 型（概念） | 説明 |
|---|---|---|
| ID | ID | 一意識別子 |
| AccountID | ID | 紐づく Account（企業） |
| CompanyName | String | 企業名 |
| BusinessDescription | Text | 事業内容 |
| Culture | Text | 社風 |
| Size | String | 企業規模 |
| UpdatedAt | DateTime | 最終更新日時 |

**関連**: 1つの Account（企業）に対して1件（1:1）。複数の JobPosting を持つ（1:N）

---

### 4. JobPosting（求人情報）
US-C3, US-C4, US-S3, US-S5 に対応。

| 属性 | 型（概念） | 説明 |
|---|---|---|
| ID | ID | 一意識別子 |
| CompanyID | ID | 紐づく CompanyProfile |
| JobType | String | 職種 |
| Description | Text | 業務内容 |
| Conditions | Object | 条件（給与、勤務時間、必要スキル等） |
| Location | String | 勤務地 |
| Status | Enum（Open / Closed） | 公開状態（ClosePostingにより Closed へ遷移） |
| CreatedAt / UpdatedAt | DateTime | 作成・更新日時 |

**関連**: CompanyProfile に紐づく（N:1）。Application・Search・Recommendation から参照される

---

### 5. Application（応募）
US-S6, US-S7, US-C5, US-C6, US-C7 に対応。

| 属性 | 型（概念） | 説明 |
|---|---|---|
| ID | ID | 一意識別子 |
| StudentID | ID | 応募した学生（StudentProfile） |
| JobID | ID | 応募先の求人（JobPosting） |
| Status | Enum | 選考ステータス（[business-rules.md](business-rules.md) のステータスライフサイクル参照） |
| StatusHistory | List\<StatusChangeRecord\> | ステータス変更履歴（変更前後の状態、変更日時） |
| AppliedAt | DateTime | 応募日時 |

**関連**: StudentProfile（N:1）と JobPosting（N:1）の組み合わせ。同一の (StudentID, JobID) は一意（[business-rules.md](business-rules.md) の重複応募禁止ルール参照）

#### StatusChangeRecord（ステータス変更履歴の構成要素）
| 属性 | 型（概念） | 説明 |
|---|---|---|
| FromStatus / ToStatus | Enum | 変更前後のステータス |
| ChangedAt | DateTime | 変更日時 |
| ChangedBy | Enum（Company / Student） | 変更主体（企業による更新か、学生による辞退か） |

---

### 6. Notification（通知）
US-S8, US-C7（連携）に対応。

| 属性 | 型（概念） | 説明 |
|---|---|---|
| ID | ID | 一意識別子 |
| TargetUserID | ID | 通知の宛先となる Account ID |
| EventType | Enum | 通知イベント種別（[business-rules.md](business-rules.md) のイベント種別一覧参照） |
| Context | Object | イベント関連情報（例: 関連する応募ID、求人ID等。表示内容の組み立てに使用） |
| IsRead | Boolean | 既読フラグ |
| CreatedAt | DateTime | 発行日時 |

**関連**: Account（宛先）に紐づく（N:1）。Application のステータス変更や新規応募などのイベントから発行される

---

## エンティティ関連図（概念）

```
Account ──1:1── StudentProfile ──┐
   │                              │
   └──1:1── CompanyProfile        │
                  │               │
                  │ 1:N           │ 参照
                  ▼               ▼
             JobPosting ◄──N:1── Application ──N:1── (StudentProfile)
                  │                   │
                  │ 参照               │ イベント発行
                  ▼                   ▼
         Search / Recommendation   Notification ──N:1── Account（宛先）
         （JobPostingを検索・選出）
```

> 補足: 矢印は主要な参照・依存関係を示す概念図であり、厳密なER図ではありません。詳細なテーブル設計・インデックス設計はInfrastructure Designで定義します。
