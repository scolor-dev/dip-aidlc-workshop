# Frontend Web — 学生向けインターンマッチングアプリ

学生・企業向けのブラウザUIを提供するSPA（Vue 3 + Vite）。[application-design.md](../aidlc-docs/inception/application-design/application-design.md) で定義された7機能モジュールをミラー構成で実装しています。

## 技術スタック

- Vue 3（Composition API / `<script setup>`）
- Vite（ビルドツール）
- Vue Router（SPAルーティング）
- Pinia（状態管理。認証状態を保持）
- Vitest（単体テスト）

## セットアップ・起動方法

```bash
cd frontend
npm install
npm run dev       # 開発サーバー起動（http://localhost:5173）
npm run build     # 本番ビルド
npm run test      # 単体テスト実行
```

## ⚠️ モックAPIについて

**現時点では Backend API（`/backend`）に対する実際のHTTP通信は行わず、`src/api/mock/` 配下のモックAPIレイヤーで動作します。**

- `src/api/mock/db.js`: メモリ上のシードデータ（学生・企業アカウント、プロフィール、求人、応募、通知）
- `src/api/mock/delay.js`: 擬似的なネットワーク遅延（ローディング表示の確認用）
- 各フィーチャーモジュールの `api.js` は、Backend のエンドポイントに対応する関数シグネチャ・レスポンス形を持ちますが、内部ではモックDBを参照・更新します
- ページをリロードするとシードデータの状態に戻ります（永続化しません）

### デモ用アカウント

| 種別 | メールアドレス | パスワード |
|---|---|---|
| 学生 | student1@example.com | password1 |
| 学生（プロフィール未入力） | student2@example.com | password1 |
| 企業 | company1@example.com | password1 |
| 企業 | company2@example.com | password1 |

### Backend API への接続切り替え（将来対応）

Backend Unit（Go）の実装が完了した際は、各モジュールの `api.js` の実装を `fetch`/`axios` ベースのHTTPクライアントに差し替えるだけで統合できるよう、関数シグネチャ・戻り値の形を Backend の [domain-entities.md](../aidlc-docs/construction/backend-api/functional-design/domain-entities.md) に揃えています。接続先の切り替えは `.env` の環境変数で行う想定です（`.env.example` 参照）。

## ディレクトリ構成

```
src/
├── api/mock/            # モックAPI基盤（シードデータ・遅延ユーティリティ）
├── assets/              # グローバルスタイル
├── features/            # 7つのフィーチャーモジュール（バックエンドとミラー構成）
│   ├── auth/            # ログイン・新規登録
│   ├── studentprofile/  # 学生プロフィール
│   ├── search/          # 求人検索・詳細・おすすめ求人
│   ├── application/     # 応募状況・応募者管理
│   ├── companyjob/      # 企業プロフィール・求人管理
│   └── notification/    # 通知一覧・バッジ
├── layouts/             # 共通レイアウト（ヘッダー・ナビゲーション）
├── router/              # ルーティング定義・認証ガード
└── stores/              # Piniaストア（認証状態）
```

詳細な画面構成・コンポーネント設計は [frontend-components.md](../aidlc-docs/construction/frontend-web/functional-design/frontend-components.md) を参照してください。

## 対応ストーリー

全15ストーリー（US-S1〜S8, US-C1〜C7）に対応しています。詳細は [unit-of-work-story-map.md](../aidlc-docs/inception/application-design/unit-of-work-story-map.md) を参照してください。
