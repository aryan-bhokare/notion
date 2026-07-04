# Notion Clone

A collaborative, block-based document editor with an AI agent — built with Go, React, and PostgreSQL.

## Project docs

| File | Purpose |
|---|---|
| `HANDOFF.md` | **Start here** — guardrails, stack decisions, working rules |
| `PLAN.md` | Phase-by-phase task checklist |
| `ARCHITECTURE.md` | Design patterns, data model, folder structure |
| `EDITOR.md` | Collaborative editor design (the hard part) |
| `REQUIREMENTS.md` | Original 50-question requirements |

## Prerequisites

- Go 1.21+
- Docker + Docker Compose
- Node 18+

## Running locally

### 1. Start infrastructure
```bash
docker compose up -d
```
This starts Postgres (with pgvector), Redis, and MinIO.

### 2. Start the Go backend
```bash
cd backend
cp .env.example .env   # fill in your OpenAI key
go mod tidy
go run ./cmd/api
```
Server runs on `http://localhost:8080`.

### 3. Start the React frontend
```bash
cd web
npm install
npm run dev
```
Frontend runs on `http://localhost:5173`.

### 4. Verify Phase 0
- `curl http://localhost:8080/api/v1/healthz` → `{"status":"ok",...}`
- Open `http://localhost:5173` → shows "✅ connected"

## Stack

- **Backend:** Go, chi, PostgreSQL (pgvector), Redis, MinIO, Asynq, goose
- **Frontend:** React, TypeScript, Vite
- **AI:** OpenAI (gpt-4o-mini)
- **Real-time:** Server-authoritative block operations over WebSockets + Redis pub/sub
