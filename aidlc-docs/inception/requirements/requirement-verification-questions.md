# 要件確認質問（学生向けインターンマッチングアプリ）

各質問の選択肢から最も近いものを選び、`[Answer]:` の後に記号（A, B, C...）を記入してください。
当てはまる選択肢が無い場合は最後の「Other」を選び、説明を記入してください。すべて回答後、完了をお知らせください。

---

## Question 1: 主な利用者層
このアプリの主な利用者は誰ですか？（複数の立場が関わる場合も、中心となる利用者を選んでください）

A) 学生（インターン先を探す側）のみ
B) 企業・採用担当者（学生を募集する側）のみ
C) 学生と企業の両方（マッチングの両面）
D) 学生・企業に加えて大学のキャリアセンター等の第三者も関与
X) Other (please describe after [Answer]: tag below)

[Answer]: C

---

## Question 2: コア機能（マッチングの仕組み）
「マッチング」の中心機能として、どのようなイメージをお持ちですか？

A) 求人検索・一覧表示と応募（従来の求人サイト型）
B) プロフィール・希望条件に基づくレコメンド（おすすめ表示型）
C) 双方向のスワイプ/いいね方式でマッチが成立する仕組み（マッチングアプリ型）
D) 企業からのスカウト機能を中心とした仕組み
X) Other (please describe after [Answer]: tag below)

[Answer]: A, B

---

## Question 3: 必須となる主要機能
最初のバージョン（MVP）に含めたい機能はどれですか？（最も重要なものを1つ選択）

A) 学生プロフィール作成・企業/求人の検索閲覧・応募機能
B) 上記に加えてメッセージ機能（学生・企業間のチャット）
C) 上記に加えて応募状況管理（選考ステータスの追跡）・通知機能
D) フル機能（プロフィール、検索、応募、メッセージ、通知、レビュー等を含む包括的なプラットフォーム）
X) Other (please describe after [Answer]: tag below)

[Answer]: A, C

---

## Question 4: プラットフォーム
どのような形態で提供しますか？

A) Webアプリケーション（PC・スマホブラウザ対応のレスポンシブWeb）
B) モバイルアプリ（iOS/Android）
C) Web + モバイルアプリの両方
D) まずはWebのみで小さく始めて、将来的にモバイル対応を検討
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

## Question 5: 認証・アカウント管理
ユーザー認証はどのように行いたいですか？

A) メールアドレス + パスワードによる基本認証
B) ソーシャルログイン（Google等）を中心とした認証
C) 大学のメールアドレス（ドメイン制限）等による学生確認を含む認証
D) 認証は最小限・簡易にして、まずは機能のプロトタイプを優先
X) Other (please describe after [Answer]: tag below)

[Answer]: A

---

## Question 6: データ・企業情報の扱い
求人情報・企業情報はどのように管理しますか？

A) 企業が自身でアカウントを作成し、求人情報を登録・管理する
B) 運営者（管理者）が求人情報を代行して登録・管理する
C) 外部の求人API/データソースと連携して取り込む
D) まずはダミーデータ・サンプルデータで機能を検証する（実データ連携は後回し）
X) Other (please describe after [Answer]: tag below)

[Answer]: A, D

---

## Question 7: 規模・パフォーマンスの想定
想定する利用規模はどの程度ですか？

A) 小規模（学内・特定コミュニティ向け、数百人規模のプロトタイプ/PoC）
B) 中規模（複数大学・地域単位、数千〜数万人規模）
C) 大規模（全国規模、高い可用性・拡張性が必要）
D) 現時点では規模は未定。まず動くものを作り、後から拡張を検討
X) Other (please describe after [Answer]: tag below)

[Answer]: D

---

## Question 8: 技術スタックの希望
実装に使用する技術スタックについて、希望はありますか？

A) おまかせします（要件に合わせてAIに提案してほしい）
B) 希望のスタックがある（後述の「Other」に詳細を記載してください。例：React + Node.js、Next.js、Python/Django等）
C) Cloudflare Workers / Pages 等、Cloudflareプラットフォームでの構築を希望
D) シンプルな構成（フロントエンドのみ、または最小限のバックエンド）で十分
X) Other (please describe after [Answer]: tag below)

[Answer]: バックエンド Go フロントエンド Vue

---

## Question 9: 開発のゴール・優先度
このプロジェクトを通じて最も重視したいことは何ですか？

A) 動くプロトタイプを素早く作り、AI-DLCのループを体験すること
B) 実際に学生・企業に使ってもらえる完成度の高いアプリを目指すこと
C) 特定の技術・アーキテクチャパターンを学ぶこと
D) ポートフォリオ・デモ用として見栄えの良いものを作ること
X) Other (please describe after [Answer]: tag below)

[Answer]: A, D

---

## Question: Property-Based Testing Extension
プロパティベーステスト（PBT）のルールをこのプロジェクトで適用しますか？

A) Yes — すべてのPBTルールをブロッキング制約として適用する（ビジネスロジック、データ変換、シリアライズ、状態を持つコンポーネントがあるプロジェクトに推奨）
B) Partial — 純粋関数とシリアライズの往復変換のみPBTルールを適用する（アルゴリズム的複雑性が限定的なプロジェクト向け）
C) No — PBTルールはすべてスキップする（シンプルなCRUDアプリ、UIのみのプロジェクト、重要なビジネスロジックを持たない薄い統合層に適している）
X) Other (please describe after [Answer]: tag below)

[Answer]: B

---

## Question: Security Extensions
このプロジェクトでセキュリティ拡張ルールを適用しますか？

A) Yes — すべてのセキュリティルールをブロッキング制約として適用する（本番グレードのアプリケーションに推奨）
B) No — すべてのセキュリティルールをスキップする（PoC、プロトタイプ、実験的プロジェクトに適している）
X) Other (please describe after [Answer]: tag below)

[Answer]: B

---
