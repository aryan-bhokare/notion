# 📋 Implementation Plan — All Phases

> Detailed, checkbox-tracked breakdown of every phase. Check items off as you go.
> Companion to `HANDOFF.md` (orientation), `ARCHITECTURE.md` (design), `EDITOR.md` (editor).
>
> **Rules that apply to every task:** why-comments, inline Go teaching for new concepts,
> simplicity first, surgical changes, unit tests on the service layer, and a phase isn't
> "done" until its **Verify** box passes. Never store the page as an overwritable JSON blob.

**Legend:** `[ ]` todo · `[~]` in progress · `[x]` done

---

## Phase 0 — Foundations 🏗️
**Goal:** a running skeleton — infra up, Go server serving, React talking to it. Small, not a cathedral.

**Tasks**
- [x] Install Go on macOS (`brew install go`); verify `go version`
- [x] `go mod init <module>`; create hexagonal layout (`cmd/api`, `internal/domain`, `internal/service`, `internal/adapter/{http,postgres,redis,storage,openai,ws}`, `internal/worker`, `migrations`, `web`)
- [x] `docker-compose.yml`: Postgres (pgvector image), Redis, MinIO
- [x] Config loading (env-based) with a typed `Config` struct
- [x] Structured logging with **slog**
- [x] chi router + `GET /api/v1/healthz`
- [x] **Graceful shutdown** (catch SIGINT/SIGTERM, drain in-flight requests)
- [x] Wire **goose** migrations; one empty/initial migration runs
- [x] Manual DI assembly in `cmd/api/main.go` (visible wiring)
- [x] Vite **React + TS** app that calls `/api/v1/healthz` and shows status
- [x] Root `README.md` with "how to run"

**New Go concepts to explain:** packages & modules, `internal/`, structs, error handling/wrapping, `context.Context`, goroutines + signal handling for shutdown.

**Verify:** ✅ `docker compose up` brings up PG/Redis/MinIO · `go run ./cmd/api` serves · `curl /api/v1/healthz` → 200 · React page shows "connected".

---

## Phase 1 — Auth & Workspaces 🔐
**Goal:** users can sign up, log in, and own a workspace. Multi-tenancy foundation.

**Tasks**
- [x] Migrations: `users`, `workspaces`, `memberships(role: owner|admin|member)`
- [x] Domain types + repository **interfaces** (`UserRepository`, `WorkspaceRepository`)
- [x] Postgres repository implementations
- [x] Password hashing (bcrypt); never store plaintext
- [x] `AuthService`: register, login, issue **JWT**
- [x] Magic-link login — stubbed (501)
- [x] Auth **middleware** (validate JWT → put user in request context)
- [x] Handlers: `POST /api/v1/auth/register`, `/login`, `POST /api/v1/workspaces`, `GET /api/v1/workspaces`
- [x] DTOs + mappers (keep API shape separate from domain)
- [x] **Unit tests** for `AuthService` (with a fake repo — no DB) — 5/5 pass
- [x] Frontend: register/login forms, store token, create-workspace screen

**New Go concepts:** interfaces as ports, dependency injection in practice, middleware, table-driven tests, `context` value passing.

**Verify:** ✅ `AuthService` unit tests pass (5/5) · ✅ server compiles clean · ✅ register → login → token works end-to-end (verified via curl 2026-07-04)

---

## Phase 2 — Pages & Blocks (single-user) 🧱
**Goal:** the block data model + the **operation pipeline**, working for one user. This is the spine of the whole app — get it right.

**Tasks**
- [x] Migration: `pages`, `blocks`, `block_operations`
- [x] Define operation types: `insert_block`, `update_block_property`, `move_block`, `delete_block`
- [x] Position = float64 midpoint (append at end = max+1000, insert between = (a+b)/2)
- [x] `BlockService.ApplyOperation`: validate → seq → append to log → apply to blocks (one transaction)
- [x] Page load = `SELECT * FROM blocks WHERE page_id ORDER BY position` (no replay)
- [x] Handlers: page CRUD + `POST /api/v1/pages/{id}/operations`
- [x] **Unit tests:** insert, update, delete, seq monotonic, unknown op, page-not-found — 6/6 pass
- [x] Minimal frontend to create a page and fire raw operations (superseded by the Phase 3 editor)

**New Go concepts:** DB transactions, JSONB encode/decode in Go, append-only log pattern, operation routing.

**Verify:** ✅ insert_block → seq:1 · update_block_property → seq:2 · load page shows Updated! · delete_block → seq:3 · reload shows empty blocks · no document overwrite anywhere.

---

## Phase 3 — The Editor UX (built by hand) ✍️
**Goal:** a real Notion-like editing surface — but single-user still. Every edit emits a Phase-2 operation.

**Tasks**
- [ ] Decide ProseMirror integration (per-block instance vs single surface) — see `EDITOR.md` open question
- [~] Block components/node rendering for **all core block types** (✅ text, headings, lists, to-do, code, divider, quote, callout, toggle, image · ⏳ table, embed)
- [x] **Slash menu** (`/heading`, `/table`, …)
- [x] **Drag-and-drop** reordering (→ `move_block` op via fractional index)
- [ ] Nesting (indent/outdent → `parent_id` change)
- [ ] Rich text via ProseMirror (bold/italic/links/inline code) → `update_block_property` ops
- [x] Image block: upload to MinIO/S3 via the storage adapter (presigned PUT; browser → MinIO directly)
- [x] Wire every edit to the operations endpoint; load renders the tree
- [x] Debounce/batch ops sensibly (blur/Enter flush + 600ms idle debounce)

**New Go concepts:** storage adapter interface (S3/MinIO), pre-signed uploads.

**Verify:** edit a page in the browser (type, slash-insert, drag-reorder, nest, image) → reload → content persists exactly.

---

## Phase 4 — Real-Time Collaboration 🔄
**Goal:** multiple users edit the same page live. The hard phase. (Re-read `EDITOR.md`.)

**Tasks**
- [ ] WebSocket endpoint; per-page **"room"** hub in Go
- [ ] Server is the **sequencer**: receive op → assign `seq` → persist → apply → broadcast canonical order
- [ ] Client applies broadcast ops; tracks **last applied `seq`**
- [ ] **Reconnection/catch-up:** on reconnect, server replays ops after client's `seq` (or fresh `blocks` if too far behind)
- [ ] **Redis pub/sub** fan-out so multiple server instances stay in sync
- [ ] Conflict handling: different blocks = no conflict; same-block = **property-level LWW**
- [ ] **Presence/awareness:** cursors + who's online (ephemeral channel, not persisted)
- [ ] Tests: two simulated clients converge; reconnect catch-up restores state

**New Go concepts:** goroutines + channels for the hub, `select`, concurrency safety (mutex/channels), WebSocket lifecycle, Redis pub/sub.

**Verify:** two browser windows edit the same page → both see each other's changes + cursors live · kill/reopen one tab → it catches up correctly.

> **Deferred on purpose:** character-level OT for same-block text. Do NOT build it here.

---

## Phase 5 — AI (inline + sidebar + agent) 🤖
**Goal:** AI that writes/transforms text *and* an agent that edits the doc **as a synthetic user** (same op pipeline).

**Tasks**
- [ ] OpenAI adapter behind an `AIProvider` interface (swappable)
- [ ] Inline AI: highlight → improve/summarize/translate/continue (returns text → `update_block_property` op)
- [ ] Sidebar chat UI + backend endpoint
- [ ] **Agent tools** = our operations (`insert_block`, `update_block_property`, `move_block`, `delete_block`, `generate_image`) exposed as function-calling tools
- [ ] Agent loop: model tool-call → **validate** → apply via the *same* `BlockService.ApplyOperation` a human uses → result back to model
- [ ] Image generation runs as an **Asynq background job**; UI shows "generating…" placeholder, swaps in when done
- [ ] Guardrails: AI can't do anything a user couldn't (same auth/validation path)
- [ ] Tests: agent tool-calls produce valid ops; AI edit + concurrent human edit both survive

**New Go concepts:** Asynq workers, job enqueue/handler, fan-out via queue, interface-based provider swapping (Strategy/Adapter).

**Verify:** highlight text → "improve" rewrites it · ask agent "add a heading and a 3-item to-do list" → it appears via real ops · AI editing while a human types doesn't clobber.

---

## Phase 6 — Comments, Mentions, Notifications 💬
**Goal:** collaboration features around the document.

**Tasks**
- [ ] Migrations: `comments` (attached to block/page), `notifications`
- [ ] Comment CRUD + threads; resolve/unresolve
- [ ] `@mention` parsing → creates a notification
- [ ] Notification list/read endpoints; real-time push over the existing WebSocket
- [ ] Email notification = background job (can be stubbed initially)
- [ ] Frontend: comment UI, mention autocomplete, notification bell
- [ ] Unit tests for mention-parsing + notification creation

**Verify:** comment on a block · `@mention` a member → they get a notification (live).

---

## Phase 7 — Database Tables & Templates 🗂️ (owner must-haves)
**Goal:** Notion's database-block (table view) + reusable templates.

**Tasks**
- [ ] Database block: schema for columns (text, number, select, date, checkbox), rows as blocks/records
- [ ] Table view UI: add/edit/delete rows & columns; cell editing → ops
- [ ] (Stretch) sort/filter on the table view
- [ ] Templates: save a page (tree of blocks) as a template; instantiate a new page from it
- [ ] Migrations for `database_schemas` / `templates`
- [ ] Tests: table CRUD; template instantiate produces correct block tree

**Verify:** create a table, add typed columns + rows · save a page as a template · create a new page from it.

---

## Phase 8 — Hardening & Deploy 🛡️
**Goal:** production-readiness basics and a live URL.

**Tasks**
- [ ] **Prometheus** metrics (request counts/latency, op throughput) + `/metrics`
- [ ] **Rate limiting** middleware (the reserved slot — start with per-user AI limits)
- [ ] Full test pass; raise coverage on service layer
- [ ] Structured error responses; request IDs in logs
- [ ] Dockerfile for the Go binary + frontend build; production docker-compose
- [ ] Deploy to **Fly.io or Railway**; managed Postgres + Redis; S3 for files
- [ ] Basic CI (build + test on push)
- [ ] Smoke-test the live deployment

**New Go concepts:** Prometheus instrumentation, multi-stage Docker builds, env-based config per environment.

**Verify:** app is live on a URL · `/metrics` serves · CI green · core flows work in prod.

---

## Parked (do NOT build early)
Pull into a phase only when the owner asks:
- [ ] Markdown import/export
- [ ] Kanban / calendar views
- [ ] **RAG / semantic search** (pgvector already installed; build when "chat with your workspace" is wanted)
- [ ] Offline / local-first
- [ ] Public page sharing (publish to URL)
- [ ] OAuth (Google/GitHub)
- [ ] Character-level OT for same-block concurrent text
- [ ] Per-page permissions (currently workspace-level only)

---

## Milestones (resume-worthy checkpoints)
- **After Phase 4:** live collaborative block editor — already impressive.
- **After Phase 5:** AI agent co-editing — the headline feature.
- **After Phase 8:** deployed, hardened, full-stack Go + React product.
