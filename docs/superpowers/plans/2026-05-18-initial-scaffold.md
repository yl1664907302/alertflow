# AlertFlow Initial Scaffold Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the first runnable AlertFlow skeleton with a tested Go normalization core, minimal webhook API, React + Semi admin shell, and local Docker dependencies.

**Architecture:** Keep the first slice as a modular monorepo: `backend/` owns canonical alert processing and HTTP APIs, `frontend/` owns the Semi Design console, and `deploy/` owns local dependency composition. MySQL and Redis are declared from the start, but the first API implementation uses an in-memory namespace store so the canonical event contract can be exercised before persistence is added.

**Tech Stack:** Go 1.24, standard `net/http`, MySQL 8, Redis 7, React, TypeScript, Vite, Semi Design.

---

### Task 1: Repository Skeleton

**Files:**
- Create: `.gitignore`
- Create: `README.md`
- Create: `backend/go.mod`
- Create: `backend/cmd/alertflow/main.go`
- Create: `deploy/docker-compose.yml`

- [ ] Add a monorepo skeleton with backend, frontend, deploy, and docs directories.
- [ ] Keep generated artifacts, binaries, logs, `node_modules`, and local env files ignored.
- [ ] Document local development commands in the root README.

### Task 2: Canonical Alert Core

**Files:**
- Create: `backend/internal/alert/event.go`
- Create: `backend/internal/mapping/mapper.go`
- Create: `backend/internal/mapping/mapper_test.go`
- Create: `backend/internal/keys/keys.go`
- Create: `backend/internal/keys/keys_test.go`

- [ ] Write failing tests for namespace field mapping from arbitrary JSON into a canonical `AlertEvent`.
- [ ] Write failing tests for status/severity value maps and governance key rendering.
- [ ] Implement minimal code for JSON path extraction, value normalization, and key hashing.
- [ ] Run `go test ./...` from `backend/`.

### Task 3: Minimal HTTP API

**Files:**
- Create: `backend/internal/httpapi/server.go`
- Create: `backend/internal/httpapi/server_test.go`
- Modify: `backend/cmd/alertflow/main.go`

- [ ] Write failing HTTP tests for health check, namespace creation, namespace listing, and webhook ingestion.
- [ ] Implement the minimal in-memory namespace registry and webhook handler.
- [ ] Return a mapped `AlertEvent` and generated keys from webhook ingestion for early validation.
- [ ] Run `go test ./...` from `backend/`.

### Task 4: Semi Frontend Shell

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/index.html`
- Create: `frontend/tsconfig.json`
- Create: `frontend/tsconfig.node.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/src/main.tsx`
- Create: `frontend/src/App.tsx`
- Create: `frontend/src/mockData.ts`
- Create: `frontend/src/styles.css`

- [ ] Add a Vite React app using Semi Design.
- [ ] Build a console shell with sidebar navigation, metric cards, current alert table, namespace table, and storm summary panel.
- [ ] Keep data local and typed for this first slice.
- [ ] Run `npm install` and `npm run build` from `frontend/`.

### Task 5: Verification

**Files:**
- Modify as needed based on verification failures.

- [ ] Run `go test ./...` from `backend/`.
- [ ] Run `npm run build` from `frontend/`.
- [ ] Confirm Docker Compose config is syntactically valid with `docker compose -f deploy/docker-compose.yml config`.
- [ ] Report remaining gaps clearly.
