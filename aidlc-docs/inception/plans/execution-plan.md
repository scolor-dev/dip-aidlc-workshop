# Execution Plan: 学生向けインターンマッチングアプリ

## Detailed Analysis Summary

### Transformation Scope
- **Project Type**: Greenfield（新規構築）。既存コードベースは存在しないため、変換スコープの分析（Brownfield固有の項目）は対象外
- **Primary Changes**: ゼロからのフルスタックアプリケーション構築（バックエンド: Go API、フロントエンド: Vue Webアプリ）
- **Related Components**: 認証、学生プロフィール管理、企業・求人管理、検索/レコメンド（マッチング）、応募管理、応募状況・通知 — [stories.md](../user-stories/stories.md) の15ストーリーに対応する機能群

### Change Impact Assessment
- **User-facing changes**: Yes — 学生・企業向けの全機能がユーザー向けの新規構築
- **Structural changes**: Yes — システムアーキテクチャ全体を新規に設計・構築する
- **Data model changes**: Yes — User/Student/Company/JobPosting/Application/Notification 等の新規データモデルが必要
- **API changes**: Yes — Vue フロントエンドと Go バックエンド間のAPI契約を新規に設計する
- **NFR impact**: Yes — 認証方式、データベース選定、PBTフレームワーク選定（要件定義書 §5.5: PBT Partial適用）など、技術スタック決定に関わるNFRの検討が必要

### Risk Assessment
- **Risk Level**: Low（新規構築のため既存システムへの影響が無く、ロールバックの概念自体が発生しない。ただし複数ペルソナにまたがるマッチング・ステータス管理ロジックがあるため、設計の整合性確保には注意が必要）
- **Rollback Complexity**: Easy（本番運用前のプロトタイプ構築であるため）
- **Testing Complexity**: Moderate（学生・企業の双方向フロー、検索/レコメンド、応募ステータスのライフサイクルなど、複数シナリオの整合的なテストが必要）

## Workflow Visualization

```mermaid
flowchart TD
    Start(["User Request"])

    subgraph INCEPTION["INCEPTION PHASE"]
        WD["Workspace Detection<br/><b>COMPLETED</b>"]
        RE["Reverse Engineering<br/><b>SKIPPED (Greenfield)</b>"]
        RA["Requirements Analysis<br/><b>COMPLETED</b>"]
        US["User Stories<br/><b>COMPLETED</b>"]
        WP["Workflow Planning<br/><b>IN PROGRESS</b>"]
        AD["Application Design<br/><b>EXECUTE</b>"]
        UG["Units Generation<br/><b>EXECUTE</b>"]
    end

    subgraph CONSTRUCTION["CONSTRUCTION PHASE"]
        FD["Functional Design<br/><b>EXECUTE (per-unit)</b>"]
        NFRA["NFR Requirements<br/><b>EXECUTE (per-unit)</b>"]
        NFRD["NFR Design<br/><b>EXECUTE (per-unit)</b>"]
        ID["Infrastructure Design<br/><b>EXECUTE (per-unit)</b>"]
        CG["Code Generation<br/><b>EXECUTE (always)</b>"]
        BT["Build and Test<br/><b>EXECUTE (always)</b>"]
    end

    subgraph OPERATIONS["OPERATIONS PHASE"]
        OPS["Operations<br/><b>PLACEHOLDER</b>"]
    end

    Start --> WD
    WD -.-> RE
    WD --> RA
    RE --> RA
    RA --> US
    US --> WP
    WP --> AD
    AD --> UG
    UG --> FD
    FD --> NFRA
    NFRA --> NFRD
    NFRD --> ID
    ID --> CG
    CG -->|Next Unit| FD
    CG --> BT
    BT -.-> OPS
    BT --> End(["Complete"])

    style WD fill:#4CAF50,stroke:#1B5E20,stroke-width:3px,color:#fff
    style RA fill:#4CAF50,stroke:#1B5E20,stroke-width:3px,color:#fff
    style US fill:#4CAF50,stroke:#1B5E20,stroke-width:3px,color:#fff
    style WP fill:#4CAF50,stroke:#1B5E20,stroke-width:3px,color:#fff
    style CG fill:#4CAF50,stroke:#1B5E20,stroke-width:3px,color:#fff
    style BT fill:#4CAF50,stroke:#1B5E20,stroke-width:3px,color:#fff
    style RE fill:#BDBDBD,stroke:#424242,stroke-width:2px,stroke-dasharray: 5 5,color:#000
    style AD fill:#FFA726,stroke:#E65100,stroke-width:3px,stroke-dasharray: 5 5,color:#000
    style UG fill:#FFA726,stroke:#E65100,stroke-width:3px,stroke-dasharray: 5 5,color:#000
    style FD fill:#FFA726,stroke:#E65100,stroke-width:3px,stroke-dasharray: 5 5,color:#000
    style NFRA fill:#FFA726,stroke:#E65100,stroke-width:3px,stroke-dasharray: 5 5,color:#000
    style NFRD fill:#FFA726,stroke:#E65100,stroke-width:3px,stroke-dasharray: 5 5,color:#000
    style ID fill:#FFA726,stroke:#E65100,stroke-width:3px,stroke-dasharray: 5 5,color:#000
    style OPS fill:#BDBDBD,stroke:#424242,stroke-width:2px,stroke-dasharray: 5 5,color:#000
    style INCEPTION fill:#BBDEFB,stroke:#1565C0,stroke-width:3px,color:#000
    style CONSTRUCTION fill:#C8E6C9,stroke:#2E7D32,stroke-width:3px,color:#000
    style OPERATIONS fill:#FFF59D,stroke:#F57F17,stroke-width:3px,color:#000
    style Start fill:#CE93D8,stroke:#6A1B9A,stroke-width:3px,color:#000
    style End fill:#CE93D8,stroke:#6A1B9A,stroke-width:3px,color:#000

    linkStyle default stroke:#333,stroke-width:2px
```

## Phases to Execute

### 🔵 INCEPTION PHASE
- [x] Workspace Detection (COMPLETED) — Greenfield と判定
- [x] Reverse Engineering (SKIPPED) — Greenfieldのため不要
- [x] Requirements Analysis (COMPLETED) — requirements.md 承認済み
- [x] User Stories (COMPLETED) — 4ペルソナ・15ストーリー承認済み
- [x] Execution Plan (IN PROGRESS) — 本ドキュメント
- [ ] Application Design - **EXECUTE**
  - **Rationale**: ゼロからの新規構築であり、認証、学生プロフィール、企業・求人管理、検索/レコメンド（マッチング）、応募管理、通知という複数のサービス/コンポーネントの責務分担とインターフェース（メソッド・依存関係）を定義する必要がある
- [ ] Units Generation - **EXECUTE**
  - **Rationale**: バックエンド（Go API）とフロントエンド（Vue Webアプリ）という技術スタックの異なる領域に加え、複数の機能ドメイン（認証/プロフィール/求人管理/マッチング/応募管理）を持つため、構造化された実装単位への分解が実装計画の質を高める

### 🟢 CONSTRUCTION PHASE
*(各ユニットのPer-Unit Loopにて、ユニットごとに最終的な実行要否を再評価します。以下は現時点での推奨方針です)*

- [ ] Functional Design - **EXECUTE (主にバックエンドユニット)**
  - **Rationale**: User/Student/Company/JobPosting/Application/Notification 等の新規データモデル設計、および検索/レコメンドのマッチングロジックや応募ステータスのライフサイクル管理という複雑な業務ロジックの設計が必要。PBT拡張（Partial適用）に基づき、テスト対象プロパティの識別（PBT-01関連）もこの段階で行う
- [ ] NFR Requirements - **EXECUTE**
  - **Rationale**: 認証方式の詳細化、データベース選定、PBTフレームワーク選定（Go向け: 要件定義書で言及の `rapid` 等）、性能・セキュリティの基本方針の確定が必要。要件定義書 §5.5 のPBT Partial適用（PBT-09: フレームワーク選定）に対応
- [ ] NFR Design - **EXECUTE**
  - **Rationale**: NFR Requirementsで特定した非機能要件（認証、DB、テスト基盤等）を論理コンポーネント・パターンへ落とし込む必要がある
- [ ] Infrastructure Design - **EXECUTE（簡易レベル）**
  - **Rationale**: PoC/プロトタイプ規模のデプロイ構成（ホスティング、DB、開発・実行環境）を決定する必要がある。ただし大規模なインフラ設計は不要なため、簡易な構成定義にとどめる
- [x] Code Generation - EXECUTE (ALWAYS)
  - **Rationale**: 実装計画とコード生成は必須
- [x] Build and Test - EXECUTE (ALWAYS)
  - **Rationale**: ビルド・テスト・検証手順の整備は必須。PBT拡張（Partial）に基づくテスト指示も含む

### 🟡 OPERATIONS PHASE
- [ ] Operations - PLACEHOLDER
  - **Rationale**: 将来のデプロイ・運用ワークフロー拡張用のプレースホルダー（現段階では対象外）

## Estimated Timeline
- **Total Stages**: 9（Application Design, Units Generation + Per-Unit: Functional Design, NFR Requirements, NFR Design, Infrastructure Design, Code Generation + Build and Test）
- **Estimated Duration**: AI-DLCループの体験を主目的とする小規模PoCのため、各ステージを小さく・素早く回す想定（具体的な工数見積りは行わず、各ステージの承認ゲートを通じて柔軟に調整）

## Success Criteria
- **Primary Goal**: 学生がプロフィールを作成し求人を検索・応募でき、企業が求人を登録・応募者を管理できる、動作するMVPプロトタイプの完成
- **Key Deliverables**:
  - Application Design（コンポーネント定義・サービス設計）
  - Units（ユニット分割と依存関係の定義）
  - 各ユニットの機能設計・NFR設計・インフラ設計
  - 動作するコード（バックエンド: Go API、フロントエンド: Vue Webアプリ）
  - ビルド・テスト手順（PBT Partial適用を含む）
- **Quality Gates**:
  - 各ステージでのユーザー承認ゲート
  - PBT拡張（Partial: PBT-02, 03, 07, 08, 09）の遵守確認
  - 要件定義書のMVPスコープ（§4.1）とユーザーストーリー（15件）への準拠確認
