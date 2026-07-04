# 🚀 START HERE — Implementation Handoff

> **You are the implementing agent. Read this file first, then the three docs it links.**
> Planning is done. No code exists yet. Your job is to build it phase by phase.

---

## What we're building (one paragraph)

A **Notion clone** (web only): a collaborative, block-based document editor with an AI
agent that can edit alongside users. **Go modular monolith** backend + **React/TypeScript**
frontend. It must be **clean and scalable-by-design** (not micro-services, not over-built).
This is a **learning + resume project** for the owner, who is **learning Go as we build** —
so *how* the code reads matters as much as that it works.

---

## The 3 docs you must read before coding

1. **`ARCHITECTURE.md`** — the stack, the design patterns we use (and where), the data model, folder structure, and the **8-phase roadmap**. This is your map.
2. **`EDITOR.md`** — the collaborative editor design. **The most important and most error-prone part.** Read it twice.
3. **`REQUIREMENTS.md`** — the owner's 50 answered questions (the source of every decision).

---

## ⛔ The #1 rule — do NOT repeat the failure that motivated this project

The owner's previous attempt stored the document as **one JSON blob** and had users + AI
do **read-modify-write of the whole blob**. It corrupted data constantly (lost updates),
and the AI overwriting stale state was the worst offender.

**Therefore, NEVER:**
- ❌ Store the document/page as a single JSON blob that gets overwritten.
- ❌ Do read-the-whole-doc → mutate → write-the-whole-doc.
- ❌ Give the AI a separate edit/merge path from humans.

**ALWAYS (the model in `EDITOR.md`):**
- ✅ **Every block is its own row** with its own UUID (`blocks` table). Page = `parent_id` tree.
- ✅ Clients send **operations** (`insert_block`, `update_block_property`, `move_block`, `delete_block`), never document state.
- ✅ The **Go server is the per-page sequencer**: assign `seq` → append to `block_operations` log → apply to canonical `blocks` rows → broadcast canonical order.
- ✅ **The AI agent is a synthetic user** — it emits the *same operations* through the *same pipeline*. AI-vs-user must be the identical code path as user-vs-user.
- ✅ Conflicts: different blocks never conflict; same-block = property-level **last-writer-wins** for now; character-level OT for in-block text is **deferred to a later phase** (don't build it early).

If you ever feel tempted to serialize the whole page and save it, **stop** — that's the bug.

---

## How to work (owner's standing rules — from CLAUDE.md)

1. **Comment the *why*, not the *what*.** Every non-obvious line/decision gets a short
   `// why we did this` comment. This is non-negotiable — it's how the owner learns.
2. **Teach Go inline.** The owner is new to Go. The first time you use a Go concept
   (goroutines, channels, interfaces, `internal/`, functional options, `context`, error
   wrapping, graceful shutdown, etc.), add a brief plain-language explanation in a comment
   or in your message.
3. **Simplicity first.** Minimum code that solves the task. No speculative abstractions,
   no config/flexibility that wasn't asked for. If it's 200 lines and could be 50, rewrite.
4. **Surgical changes.** Touch only what the task needs. Don't refactor unrelated code.
5. **Think before coding.** State assumptions; if there are real interpretation choices,
   ask rather than guess silently.
6. **Goal-driven.** Each phase has a **verify** step — don't call a phase done until it passes.
7. **Unit tests from the start** on the service/use-case layer (owner asked for this).

---

## Locked stack (do not re-litigate — see `ARCHITECTURE.md §0` for full table + why)

- **Backend:** Go modular monolith, **hexagonal/clean architecture**, **chi** router, **manual DI** (no wire/fx), **goose** migrations, **Asynq** (Redis) background jobs, **slog** logs + **Prometheus** metrics, `/api/v1` versioning.
- **Data:** **PostgreSQL** (+ **pgvector** installed but RAG deferred), **Redis**, **MinIO**→S3 for files. **Every table carries `workspace_id`** (sharding-ready multi-tenancy — this is the "scalable from day one" decision).
- **Frontend:** **React + TypeScript + Vite**. Block editor built **by hand**; ProseMirror only for in-block rich text.
- **AI:** **OpenAI**, smaller models (e.g. `gpt-4o-mini`), non-streaming v1, inline + sidebar + action-taking agent. Wrap behind an adapter interface so it's swappable.
- **Auth:** email/password + magic links + JWT; workspace-level permissions.

---

## The roadmap (build in this order — full detail in `ARCHITECTURE.md §8`)

Each phase is demoable and ends with a concrete **verify**.

| Phase | What | Verify |
|---|---|---|
| **0** | Foundations: install Go, docker-compose (PG/Redis/MinIO), Go skeleton (hexagonal layout, config, slog, graceful shutdown, `/healthz`, goose wired), Vite React app hitting the API | `docker compose up` works; `/healthz` → 200; React shows "connected" |
| **1** | Auth & workspaces (email/password + JWT, magic-link stub, memberships/roles) | sign up, log in, create workspace; AuthService unit tests pass |
| **2** | Pages & blocks data model + `block_operations` log + op types, single-user | create page; add/edit/move/delete blocks via ops; load = read `blocks` |
| **3** | The editor UX by hand: slash menu, drag-drop, node rendering, all block types, ProseMirror for rich text; every edit → an op | edit a page in browser; reload; content persists |
| **4** | Real-time: WebSocket sequencer + Redis pub/sub fan-out + reconnection/catch-up by `seq`; property-level LWW | two browser windows edit the same page live |
| **5** | AI: OpenAI adapter, inline transforms, sidebar chat, **agent emits block ops as a synthetic user**, image gen via Asynq | highlight → improve; ask agent to "add a heading + to-do list" and watch it apply |
| **6** | Comments, mentions, notifications | @mention produces a notification |
| **7** | DB tables (table view) + templates (owner must-haves) | create a table, add rows; save page as template |
| **8** | Hardening: Prometheus, rate limiting, full test pass, deploy to Fly.io/Railway | live URL + metrics dashboard |

**Parked nice-to-haves:** Markdown import/export, kanban/calendar, RAG/semantic search (pgvector ready), offline/local-first, public sharing, OAuth.

---

## Start with Phase 0 — concrete first steps

1. **Install Go** (owner has Docker + Node, but **not Go**). macOS: `brew install go`. Verify `go version`.
2. `go mod init` the backend; create the **hexagonal folder structure** from `ARCHITECTURE.md §7`
   (`cmd/api`, `internal/domain`, `internal/service`, `internal/adapter/{http,postgres,redis,...}`, `internal/worker`, `migrations`, `web`).
3. `docker-compose.yml` with **Postgres (pgvector image), Redis, MinIO**.
4. Minimal Go server: config loading, **slog** structured logging, **graceful shutdown**,
   a chi router with `/api/v1/healthz`. Wire **goose** for migrations.
5. Vite **React + TS** app that calls `/api/v1/healthz` and shows the result.
6. **Verify:** `docker compose up` brings up infra; `go run ./cmd/api` serves; health check returns 200; React shows "connected".

Explain each new Go concept as you introduce it. Keep Phase 0 small — it's a skeleton, not a cathedral.

---

## Quick reference — the things people get wrong here

- **`workspace_id` on every table** from the first migration. Don't add it later.
- **Blocks are rows, not JSON.** (See the #1 rule.)
- **AI uses the same op pipeline as humans.** No second code path.
- **Defer the hard parts on purpose:** in-block character OT, RAG, offline — all later. Don't build them early "to be safe."
- **Manual DI in `main.go`** — keep the wiring visible; don't reach for a DI framework.
- **chi, not Gin** — the owner is learning real `net/http`.

When in doubt, re-read `EDITOR.md` and ask the owner rather than guessing.
