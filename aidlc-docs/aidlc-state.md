# AI-DLC State Tracking

## Project Information
- **Project Name**: 学生向けインターンマッチングアプリ (Student Internship Matching App)
- **Project Type**: Greenfield
- **Start Date**: 2026-06-07
- **Current Stage**: CONSTRUCTION - Per-Unit Loop (Unit 1: Backend API) - NFR Design

## Workspace State
- **Existing Code**: No
- **Reverse Engineering Needed**: No
- **Workspace Root**: /home/sorac/workshop-repo

## Code Location Rules
- **Application Code**: Workspace root (NEVER in aidlc-docs/)
- **Documentation**: aidlc-docs/ only
- **Structure patterns**: See code-generation.md Critical Rules

## Extension Configuration
| Extension | Enabled | Decided At |
|---|---|---|
| Property-Based Testing | Partial (only PBT-02, PBT-03, PBT-07, PBT-08, PBT-09 enforced as blocking; others advisory) | Requirements Analysis |
| Security Baseline | No | Requirements Analysis |

## Execution Plan Summary
- **Total Stages**: 9 planned to execute (Application Design, Units Generation, Functional Design, NFR Requirements, NFR Design, Infrastructure Design, Code Generation, Build and Test) + Workflow Planning itself
- **Stages to Execute**: Application Design, Units Generation, Functional Design (per-unit), NFR Requirements (per-unit), NFR Design (per-unit), Infrastructure Design (per-unit, lightweight), Code Generation (always), Build and Test (always)
- **Stages to Skip**: Reverse Engineering (Greenfield — no existing code to analyze)
- See [execution-plan.md](inception/plans/execution-plan.md) for full rationale and Mermaid visualization

## Stage Progress

### 🔵 INCEPTION PHASE
- [x] Workspace Detection — Completed 2026-06-07 (Greenfield, no existing code)
- [x] Reverse Engineering — Skipped (Greenfield project, no codebase to reverse engineer)
- [x] Requirements Analysis — Approved 2026-06-07
- [x] User Stories — Approved 2026-06-07 (4 personas, 15 stories: 12 Must, 3 Should)
- [x] Workflow Planning — Approved 2026-06-07
- [x] Application Design — Approved 2026-06-07 (7 backend components mirrored by 7 frontend feature modules; hybrid orchestration; layered architecture)
- [x] Units Generation — Approved 2026-06-07 (2 units: Backend API/Go, Frontend Web/Vue; each with 7 mirrored logical modules; one-directional HTTP/REST dependency; monorepo code organization)

### 🟢 CONSTRUCTION PHASE

#### Unit 1: Backend API (Go)
- [x] Functional Design — Approved 2026-06-07 (6 domain entities, 6 business rule sets, 6 detailed business flows)
- [x] NFR Requirements — Approved 2026-06-07 (PostgreSQL, net/http+chi, bcrypt+JWT, rapid for PBT, log/slog; PBT-09 compliant)
- [x] NFR Design — Approved 2026-06-07 (fail-fast error propagation, monolith+stateless JWT, no caching/direct DB queries, JWT auth middleware+per-handler authorization checks; health check/structured logging/env-var config)
- [x] Infrastructure Design — Approved 2026-06-07 (vendor-agnostic Docker container deployment, managed PostgreSQL, no external messaging, standard load balancer, structured logging/health-check reuse, no shared infra)
- [ ] Code Generation — In Progress (Plan approved 2026-06-07; executing Part 2 — Generation, Step 1 of 13)

#### Unit 2: Frontend Web (Vue)
- [ ] Functional Design — TBD (assess when reached)
- [ ] NFR Requirements — TBD (assess when reached)
- [ ] NFR Design — TBD (assess when reached)
- [ ] Infrastructure Design — TBD (assess when reached)
- [ ] Code Generation — EXECUTE (always)

#### Final
- [ ] Build and Test — EXECUTE (always, after all units complete)

### 🟡 OPERATIONS PHASE
- [ ] Operations — Placeholder (future)

## Current Status
- **Lifecycle Phase**: CONSTRUCTION
- **Current Stage**: Per-Unit Loop — Unit 1: Backend API (Go) — Code Generation (Planning)
- **Next Stage**: Code Generation execution (Unit 1), then continue per-unit loop for Unit 2 (Frontend Web), then Build and Test
- **Status**: Functional Design, NFR Requirements, NFR Design, and Infrastructure Design all approved for Backend API. Per user's explicit instruction ("もう作り始めてください。その後の設計はすべて任せます"), Infrastructure Design was completed with AI-proposed decisions (minimal Q&A). Now creating the Code Generation plan for Backend API to begin implementation.
