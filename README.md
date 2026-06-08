# AI-DLC Kit

このリポジトリは、AI-DLC（AI-Driven Development Life Cycle）を**体験**するための始点です。

## 🚀 最初のステップ（クイックスタート）
1. 配布された **zip を展開**する（置き場所はどこでもOK。パスに日本語・スペースは避けると無難）。
2. 展開した **フォルダのルート** を、使用するAIエージェントツールで開く（ルートを開く。ツール別の準備は「4. セットアップ」）。
4. チャットに **`Using AI-DLC, <作りたいこと>`** を入力する。
5. 「AI-DLC (AI-Driven Development Life Cycle) へようこそ！」の出力が確認できたらOK！
  → その後、質問に回答 → 計画が `aidlc-docs/` に出る → **承認** → 実装 のサイクル

> 例：`Using AI-DLC, <Intent> する最小アプリを作りたい`

```
👋 AI-DLC (AI-Driven Development Life Cycle) へようこそ！

〇〇の最小アプリづくりを、適応型の開発ワークフローでご一緒します。
AI-DLCは、要件を分析し、必要な工程だけを選んで実行し、各フェーズで承認を取りながら進める仕組みです。
すべての決定はドキュメントとして残ります。

  INCEPTION（計画・設計）→ CONSTRUCTION（実装・テスト）→ OPERATIONS（運用・将来拡張）

---
🔍 Workspace Detection 完了

ワークスペースの分析結果：
- プロジェクト種別: Greenfield（新規プロジェクト）
- ソースコード・ビルドファイルは無し。AI-DLC のスキャフォールディングのみを検出
- 既存の aidlc-state.md は無し → 新規として開始
- 次のステップ: Requirements Analysis（要件分析） に進行
```

## 1. これは何？
- AI-DLC を体験するための「汎用Kit」。
  - 中身は **AI-DLC を回す仕組み（公式ルール）＋ガイド**。
- **スタックは自由**。チームごとに決める。
  - アプリの雛形は入っていない（`package.json` などなし）。スタックは AI と相談して選ぶ。

## 2. ゴール
- **両輪** ＝ AI が起点（提案）／人間が承認者（判断）。
- 目的は「完成」ではなく、**AI-DLC の loop を体験すること**。
- 時間内に完成しなくてOK。loop を1周でも回せたら達成。

## 3. 進め方（AI-DLC の loop）
1. AI が質問する → 回答 → 要件・計画（plan）が `aidlc-docs/` に書き出される
2. **承認する（承認ゲート）**
3. 承認した範囲だけ実装される
4. 動かして確認する（verify）
5. 次の Bolt（小さな単位）へ

## 4. セットアップ（ツール別）

### Claude Code の場合
- 対応不要
  - ルールは `CLAUDE.md`。
  - ルール詳細は `.aidlc-rule-details/` に同梱済み。追加コピー不要。

### Google Antigravity の場合（非公式）
- ルールは `.agents/rules/`（`01`〜`04` に分割収録済）。
- ルール詳細は `.aidlc-rule-details/`（Claude Code と共用）。
- 推奨設定：
  - Tool Permission = **request-review**
  - Non-Workspace Access = **off**
  - Telemetry = **off**
  - Artifact Review = **asks for review**
- 承認は **Artifact Review / Tool Permission: request-review** で行う。
- ※ Antigravity は awslabs 公式サポート外。**リポジトリのルート**をワークスペースとして開くこと（`.aidlc-rule-details/` の解決のため）。

### GitHub Copilot の場合
- `CLAUDE.md` の中身を `.github/copilot-instructions.md` を作成してコピー（`cp CLAUDE.md .github/copilot-instructions.md`）。
  - ルール詳細 `.aidlc-rule-details/` はそのまま使える。

### OpenAI Codex の場合
- `CLAUDE.md` の中身を `AGENTS.md` を作成してコピー（`cp CLAUDE.md AGENTS.md`）。
  - ルール詳細 `.aidlc-rule-details/` はそのまま使える。

### その他のツール（Cursor / Cline / Kiro / Amazon Q）
- 各ツールへの配置方法は **AI-DLC 公式**を参照：
  - https://github.com/awslabs/aidlc-workflows

## 6. 生成物と承認
- AI が書く成果物は `aidlc-docs/` に溜まっていく：
  - `plans/` `requirements/` `story-artifacts/` `design-artifacts/`
  - 使ったプロンプトは `prompts.md` に記録。
- ※ AI は `aidlc-docs/` 配下に自動でフォルダを作ることがあります。最初の空フォルダは置き場所の目安です。

## 心がけ（AI-DLC を進めるときに意識してほしいこと）
- **生成物は自分が責任をもって確認する** — AIの出力を鵜呑みにしない。わからなければまずはAI/チームに質問・壁打ちし、**理解してから承認する**。
- **焦らない。フェーズとステップを意識して、確実に小さく進める** — 一気に作らず、計画→承認→実装→検証を小さく回す。
- **まずは小さく作って、使いながら仮説を検証することを目指す** — 「完成」より「動かして判断できる形」。小さなシステムで試し、確かめながら育てる。
- **「早く作ること」は目的じゃない** — スピードを狙うのではなく、AIを実行主体に置いて両輪を回せば、長期的に自然と速くなる。
- **議論を楽しむ** — AIと、そしてチームでの対話そのものが学び。「自分たちはなぜここにいて、何のために作るのか」——これを忘れずに、楽しんでください。

## 参考
- AI-DLC 公式: https://github.com/awslabs/aidlc-workflows （“AI-DLC is a methodology, not a tool”）
