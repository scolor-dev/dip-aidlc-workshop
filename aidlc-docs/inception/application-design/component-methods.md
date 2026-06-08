# コンポーネント別メソッド定義（高レベル）

**注記**: ここではメソッドのシグネチャと高レベルの目的・入出力概要のみを定義します。詳細な業務ルール（バリデーション条件、エラー処理の詳細、マッチングアルゴリズムの中身等）はCONSTRUCTION フェーズの Functional Design（ユニット単位）で定義します。型名は概念的なものであり、実装時にGo/Vueそれぞれの言語慣習に合わせて調整します。

---

## 1. Auth コンポーネント

| メソッド | 目的 | 入力（概要） | 出力（概要） |
|---|---|---|---|
| `Register(accountType, email, password, profile基本情報)` | 新規アカウント登録 | アカウント種別（学生/企業）、メールアドレス、パスワード等 | 作成されたアカウントID、認証トークン |
| `Login(email, password)` | ログイン認証 | メールアドレス、パスワード | 認証トークン、アカウント情報 |
| `GetCurrentUser(token)` | 現在ログイン中のユーザー情報取得 | 認証トークン | アカウントID、種別、基本情報 |
| `VerifyToken(token)` | トークン検証（他コンポーネントが利用） | 認証トークン | 検証結果（有効/無効）、アカウントID・種別 |

---

## 2. StudentProfile コンポーネント

| メソッド | 目的 | 入力（概要） | 出力（概要） |
|---|---|---|---|
| `CreateOrUpdateProfile(studentID, プロフィール内容)` | プロフィールの作成・更新 | 学生ID、基本情報・自己紹介・スキル・希望条件 | 更新後のプロフィール |
| `GetProfile(studentID)` | プロフィール取得 | 学生ID | プロフィール内容 |
| `IsProfileComplete(studentID)` | プロフィールの完成度確認（応募・レコメンドの前提条件） | 学生ID | 完成しているかどうか、不足項目の概要 |

---

## 3. CompanyJob コンポーネント

| メソッド | 目的 | 入力（概要） | 出力（概要） |
|---|---|---|---|
| `CreateOrUpdateCompanyProfile(companyID, 企業情報)` | 企業プロフィールの作成・更新 | 企業ID、企業名・事業内容・社風・規模等 | 更新後の企業プロフィール |
| `CreateJobPosting(companyID, 求人内容)` | 求人情報の新規登録 | 企業ID、職種・業務内容・条件・勤務地等 | 作成された求人ID、求人情報 |
| `UpdateJobPosting(jobID, 求人内容)` | 求人情報の編集 | 求人ID、更新内容 | 更新後の求人情報 |
| `ClosePosting(jobID)` | 求人の募集終了（非公開化） | 求人ID | 処理結果 |
| `GetJobPosting(jobID)` | 求人詳細の取得 | 求人ID | 求人詳細情報（企業情報を含む） |

---

## 4. Search コンポーネント

| メソッド | 目的 | 入力（概要） | 出力（概要） |
|---|---|---|---|
| `SearchJobs(keyword, フィルタ条件)` | キーワード・条件による求人検索 | キーワード、業界・職種・勤務地等の絞り込み条件 | 検索結果の求人一覧（該当件数を含む） |

---

## 5. Recommendation コンポーネント

| メソッド | 目的 | 入力（概要） | 出力（概要） |
|---|---|---|---|
| `GetRecommendedJobs(studentID)` | 学生プロフィールに基づくおすすめ求人の取得 | 学生ID（内部でStudentProfileコンポーネントを参照） | おすすめ求人一覧 |

---

## 6. Application コンポーネント

| メソッド | 目的 | 入力（概要） | 出力（概要） |
|---|---|---|---|
| `SubmitApplication(studentID, jobID)` | 求人への応募 | 学生ID、求人ID | 作成された応募ID、応募結果（重複応募の場合はエラー） |
| `GetApplicationsByStudent(studentID)` | 学生視点の応募一覧取得 | 学生ID | 応募一覧（求人情報・現在のステータスを含む） |
| `GetApplicantsByJob(jobID)` | 企業視点の応募者一覧取得 | 求人ID | 応募者一覧（学生情報・ステータスを含む） |
| `UpdateApplicationStatus(applicationID, newStatus)` | 選考ステータスの更新 | 応募ID、新しいステータス | 更新結果、更新履歴。Notificationコンポーネントへの通知発行を伴う |

---

## 7. Notification コンポーネント

| メソッド | 目的 | 入力（概要） | 出力（概要） |
|---|---|---|---|
| `Publish(eventType, targetUserID, コンテキスト情報)` | 通知の発行（他コンポーネントから呼び出される、疎結合なパブリッシュ用インターフェース） | イベント種別（例: ステータス変更、新規応募）、対象ユーザーID、関連情報 | 作成された通知 |
| `GetNotifications(userID)` | 通知一覧の取得 | ユーザーID | 通知一覧（既読/未読状態を含む） |
| `MarkAsRead(notificationID)` | 通知の既読化 | 通知ID | 処理結果 |

---

## Frontend Web（フィーチャーモジュール別の主な操作）

フロントエンドはBackend APIをHTTP経由で呼び出すクライアントとして機能します。各フィーチャーモジュールが対応するBackendコンポーネントのAPIを呼び出します（詳細なAPI契約はFunctional Design / Infrastructure Designで定義）。

| フィーチャー | 主な操作（Backend API呼び出し） |
|---|---|
| Auth | 登録フォーム送信、ログインフォーム送信、ログイン状態の保持 |
| StudentProfile | プロフィール表示・編集フォームの送信 |
| CompanyJob | 企業プロフィール編集、求人登録・編集・公開停止操作 |
| Search | 検索条件フォームの送信、検索結果一覧・詳細表示 |
| Recommendation | おすすめ求人一覧の取得・表示（検索/ダッシュボード画面に統合） |
| Application | 応募操作の送信、応募状況一覧表示、応募者一覧・ステータス更新操作（企業向け） |
| Notification | 通知一覧の取得・表示、既読化操作、通知バッジ表示 |
