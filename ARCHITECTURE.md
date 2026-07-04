# Notion Clone — Architecture & Roadmap (v0, for sign-off)

> Status: **DRAFT — needs your sign-off.** Nothing is coded yet.
> This doc turns your 50 answers into concrete decisions, explains the concepts
> you asked me to explain, lists the design patterns we'll use, and lays out a
> phased plan. Read the **"⚠️ Decisions I need from you"** section at the bottom.

---

## 0. TL;DR — the stack we'll build

| Layer | Choice | Why (1-liner) |
|---|---|---|
| Frontend | **React + TypeScript + Vite** | What Notion uses (React/TS); Vite = fast dev |
| Editor | **Our own block layer**; ProseMirror only for in-block rich text | We build the block system by hand. See `EDITOR.md` |
| Real-time | **Server-authoritative block operations** over WebSockets (Notion/Linear "sync engine" model) | Server sequences ops; blocks stay queryable; AI = synthetic user. NOT a CRDT — see `EDITOR.md` |
| Backend | **Go, modular monolith** | Your choice; also what Notion does (monolith) |
| Web framework | **chi** (`net/http`-based) | Idiomatic, no magic — best for *learning* Go at scale |
| DB | **PostgreSQL** (+ **pgvector** extension) | What Notion uses; pgvector keeps AI search in one DB |
| Cache / pub-sub | **Redis** | Sessions, real-time fan-out, rate limiting later |
| Object storage | **MinIO** (dev) → **S3** (prod) | Images/files; same API both places |
| Background jobs | **Asynq** (Redis-backed queue) | Reliable async work (image gen, AI, emails) |
| AI | **OpenAI** (smaller models, e.g. gpt-4o-mini + image gen) | Your choice; non-streaming v1 |
| Migrations | **goose** | Simple, SQL-first, easy to read |
| Local dev | **docker-compose** | One command brings up Postgres/Redis/MinIO |
| Observability | **slog** (logs) + **Prometheus** (metrics) | Low-effort, std-lib-first |
| Deploy (later) | Start **Fly.io/Railway**, design for **Kubernetes/AWS** | Notion uses AWS+K8s; we don't need that complexity yet |

---

## 1. What Notion *actually* uses (grounding our "whatever Notion uses" answers)

Sources: the [data-model post](https://www.notion.com/blog/data-model-behind-notion) you linked + [Notion's Postgres sharding post](https://www.notion.com/blog/sharding-postgres-at-notion).

- **Frontend:** React + TypeScript.
- **Backend:** A **monolith** in Node.js. They did *not* split into microservices.
- **Database:** **PostgreSQL**, horizontally **sharded by `workspace_id`** (480 logical shards). The monolith routes each request to the right shard.
- **Caching:** Redis for hot blocks; read-replicas for read traffic.
- **Real-time:** WebSockets + CRDT-style conflict resolution.
- **Deploy:** AWS + Kubernetes.

**The lesson for us:** "Scalable" = (a) a **clean modular monolith** and (b) **every table carries `workspace_id`** so we *could* shard later — without rewriting anything. We will NOT build microservices, Kubernetes, or 480 shards now. We build the boundaries that make those possible later.

---

## 2. Concepts you asked me to explain

### 2a. Clean / Hexagonal architecture (Q26 — "I don't understand")

The idea in one sentence: **your business logic should not know or care whether data comes from Postgres, what web framework you use, or that the AI is OpenAI.** Those are all "details" plugged in at the edges.

Picture an onion with 3 rings:

```
        ┌─────────────────────────────────────┐
        │   HANDLERS / ADAPTERS (outer ring)   │  ← HTTP (chi), DB (Postgres),
        │   "the outside world plugs in here"  │     Redis, OpenAI, S3, WebSocket
        │   ┌─────────────────────────────┐    │
        │   │   USE-CASES / SERVICES      │    │  ← "create a page", "invite a user"
        │   │   (application logic)       │    │     orchestrates the steps
        │   │   ┌───────────────────┐     │    │
        │   │   │   DOMAIN (core)   │     │    │  ← Block, Page, Workspace, User
        │   │   │   pure Go types   │     │    │     + the rules. No imports of
        │   │   │   + interfaces    │     │    │     Postgres/HTTP/anything.
        │   │   └───────────────────┘     │    │
        │   └─────────────────────────────┘    │
        └─────────────────────────────────────┘
```

**Rule: dependencies point inward.** The domain defines an *interface* like `BlockRepository` (e.g. "I need something that can `Save(block)` and `GetByID(id)`"). The Postgres code *implements* that interface in the outer ring. The domain never imports Postgres.

**Why this matters for you:**
- You can write **unit tests** for business logic with a fake in-memory repository — no database needed (this is why you wanted unit tests from day one).
- If we ever swap Postgres for something else, or OpenAI for Claude, only the outer ring changes.
- It forces clean boundaries — the thing that makes the monolith "scalable."

> **Go concept — interfaces:** In Go, an interface is just "a list of methods." Any type that has those methods *automatically* satisfies the interface (no `implements` keyword). This is how we plug the outer ring into the core. I'll point these out as we write them.

### 2b. Dependency Injection: manual wiring vs. a framework (Q29)

"Dependency injection" sounds fancy but means: **a thing is handed its dependencies instead of creating them itself.**

```go
// NOT DI — service secretly creates its own DB connection (hard to test, rigid)
func NewPageService() *PageService {
    db := postgres.Connect("...")   // ❌ baked in
    return &PageService{db: db}
}

// DI — caller passes the dependency in (testable, swappable)
func NewPageService(repo BlockRepository) *PageService {
    return &PageService{repo: repo}  // ✅ we decide what to pass
}
```

- **Manual wiring** = in `main.go` we literally write the "assemble everything" code by hand:
  ```go
  db := postgres.New(cfg)
  blockRepo := postgres.NewBlockRepo(db)
  pageSvc := service.NewPageService(blockRepo)
  handler := http.NewPageHandler(pageSvc)
  ```
  Pros: zero magic, you *see* exactly how the app is built — **best for learning**. Cons: the wiring file grows.
- **Framework (google/wire or uber/fx):** generates/automates that wiring. Pros: less boilerplate on huge apps. Cons: magic, hides the very thing you're trying to learn.

**My recommendation: manual wiring** until it actually hurts (probably never for v1). You'll understand your whole app.

### 2c. Background jobs: goroutines vs. a worker queue (Q31)

Some work shouldn't block the user's HTTP request — e.g. generating an image with AI (slow), sending an email, computing embeddings. Two ways:

- **Plain goroutine** (`go doWork()`): Go's built-in lightweight thread. Fire-and-forget.
  - ✅ Zero infrastructure.
  - ❌ If the server crashes/restarts, the job is **lost forever**. No retries, no visibility, can't survive a deploy.
- **Worker queue (Asynq, backed by Redis):** the job is written to Redis, and separate worker processes pick it up.
  - ✅ **Survives crashes**, automatic **retries**, scheduling, a dashboard to see jobs, and you can scale workers independently.
  - ❌ One more moving part (but we already run Redis).

> **Go concept — goroutines & channels:** A goroutine is `go someFunc()` — concurrency made cheap. Channels (`ch <- value`) are how goroutines safely pass data. I'll explain these inline the first time we use them.

**My recommendation:** Use **Asynq** for anything important (AI calls, image gen, emails) because "the user's AI image silently vanished on deploy" is a bad experience. Use raw goroutines only for trivial fire-and-forget (e.g. a metric increment).

### 2d. pgvector & semantic search (Q37)

A normal search matches **words** ("invoice" finds "invoice"). **Semantic search** matches **meaning** ("money I owe" finds "invoice", "bill", "amount due").

How: an AI model turns text into a **vector** (a list of ~1500 numbers capturing meaning, called an *embedding*). Similar meanings → vectors that are close together. To search, you embed the query and find the nearest stored vectors.

**pgvector** is a Postgres **extension** that lets Postgres store these vectors and do "find nearest" queries — so we don't need a separate vector database (Pinecone/Qdrant). One DB, one backup, less ops.

> You answered **"RAG: not for now"** (Q18). So we'll **install pgvector but not build semantic search in v1.** It's ready when you want "chat with your workspace" later. Good call to defer — it's the heaviest AI feature.

---

## 3. Design patterns we'll use (your explicit request, Q1)

Each is a tool for a specific job — I'll name them in comments as we hit them so you learn *why*, not just *what*.

| Pattern | Where we use it | Why |
|---|---|---|
| **Hexagonal / Ports & Adapters** | Whole backend | Decouple core logic from DB/HTTP/AI (see §2a) |
| **Repository** | Data access (`BlockRepository`, `UserRepository`) | Hide SQL behind an interface; swap/test easily |
| **Service / Use-case** | One struct per business action | Single place for "create page" logic |
| **Dependency Injection** | `main.go` wiring | Testability + clear assembly (see §2b) |
| **Functional Options** | Constructors with many optional args | Idiomatic Go config (`WithTimeout(5s)`) |
| **Middleware (Chain of Responsibility)** | HTTP: auth, logging, rate-limit, recover | Composable cross-cutting concerns |
| **DTO + Mapper** | API request/response structs | Keep API shape separate from domain/DB |
| **Adapter** | OpenAI, S3/MinIO, Redis clients | Wrap 3rd-party SDKs behind our interfaces |
| **Strategy** | Block-type behavior; AI provider selection | Swap algorithms without `if/else` sprawl |
| **Composite** | The block tree (blocks contain blocks) | Natural fit for Notion's nested model |
| **Command + Operation Log** (event-sourcing-lite) | Editing: ops sequenced & appended to `block_operations` | Append-only changes, never overwrite state (see `EDITOR.md`) |
| **Pub/Sub (Observer)** | Real-time updates via Redis → WebSocket | Fan out the canonical op stream to all collaborators |
| **Outbox** | Reliable events for background jobs | Don't lose jobs if a DB commit succeeds but enqueue fails |
| **Graceful Shutdown** | `main.go` | Finish in-flight requests on deploy/restart |
| **Singleton (via DI)** | Config, DB pool, Redis client | One shared instance, injected everywhere |

---

## 4. The data model (mirrors Notion's block model)

From the article: **everything is a block** with `id`, `type`, `properties`, `content` (ordered child IDs = "downward pointers"), and `parent` (used for permissions = "upward pointers").

Our Postgres schema (v1), every table carrying `workspace_id` for future sharding:

```
workspaces (id, name, created_at)
users      (id, email, password_hash, name, created_at)
memberships(workspace_id, user_id, role)            -- role: owner|admin|member
pages      (id, workspace_id, title, icon, created_by, ...)  -- a page is the root block-holder
blocks     (
   id            uuid primary key,
   workspace_id  uuid not null,        -- shard key (future)
   page_id       uuid not null,        -- which page this block lives on
   parent_id     uuid null,            -- "upward pointer" (permissions/tree)
   type          text not null,        -- paragraph|heading|todo|image|table|...
   properties    jsonb not null,       -- flexible per-type data (text, checked, url...)
   position      text/numeric,         -- ordering among siblings (fractional index)
   created_at, updated_at
)
```

**Design notes:**
- **JSONB for `properties`** because block types differ wildly (a to-do has `checked`, an image has `url`) — this matches how Notion keeps blocks flexible. Structural relationships (parent/order) stay as **real columns** so we can query the tree efficiently. *(This answers Q36 "whatever Notion uses": Notion uses a hybrid — structured pointers + flexible properties.)*
- **Ordering:** we'll use **fractional indexing** (a string/number between two neighbors) so reordering one block doesn't require renumbering all siblings — important for real-time drag-and-drop without conflicts.
- **`workspace_id` everywhere** = the single most important "scalable from day one" decision.

---

## 5. Real-time collaboration (Q5, Q45 — "what Notion uses")

Notion/Linear use **server-authoritative operations** (OT + central server), **not** an off-the-shelf CRDT. We follow that model. Full reasoning + persistence design in **`EDITOR.md`**.

- **Clients send operations** (`insert_block`, `update_block_property`, `move_block`, `delete_block`), never document state.
- The **Go server is the per-page sequencer**: assigns a monotonic `seq`, appends to a `block_operations` log, applies to the canonical `blocks` rows, and broadcasts the canonical order back.
- **Redis pub/sub** fans the op stream out across multiple server instances (horizontal scale).
- Conflicts are mostly avoided by **block granularity** (different blocks = different rows = no conflict); same-block uses **property-level last-writer-wins**, with character-level OT for in-block text deferred to a later phase.

> This is the hardest part of the project. Introduced in **Phase 4**, after the basics work — not on day one.

---

## 6. AI features (Q17–23)

- **Provider:** OpenAI, **smaller models** (e.g. `gpt-4o-mini` for text, image-gen model for images). **No streaming** in v1 (simpler).
- **Both** inline (highlight → "improve/summarize/translate") **and** a sidebar chat.
- **AI agent that takes actions** (your MVP must-have): we expose our own operations (create page, insert block, edit block, generate image) as **tools/functions** the model can call. The backend validates and executes each tool call against the same use-case layer a human uses — so the AI can't do anything a user couldn't.
- Heavy/slow calls (image generation) run as **Asynq background jobs**; the UI shows a "generating…" placeholder.
- Rate limiting deferred (Q24) but the middleware slot is reserved.

---

## 7. Repository / folder structure (Go monolith, hexagonal)

```
/cmd/api/main.go            # entry point: config + DI wiring + start server
/internal/
   domain/                  # pure types + interfaces (no external imports)
      block.go, page.go, user.go, workspace.go, ports.go
   service/                 # use-cases: PageService, BlockService, AuthService, AIService
   adapter/
      http/                 # chi handlers, middleware, DTOs, router (/api/v1/...)
      postgres/             # repository implementations (SQL)
      redis/                # cache + pub/sub
      openai/               # AI adapter
      storage/              # S3/MinIO adapter
      ws/                   # WebSocket + Yjs sync
   worker/                  # Asynq job handlers
/migrations/                # goose .sql files
/web/                       # React + TS + Vite frontend
docker-compose.yml          # postgres + redis + minio
```

> **Go concept — `internal/`:** Go treats a folder named `internal` specially: code there can't be imported by other projects. It's the language enforcing "this is private to our app." Nice for clean boundaries.

---

## 8. Phased roadmap (vertical slices, each demoable)

Each phase ends with something you can run and see. We build top-to-bottom (DB → API → UI) one feature at a time, with unit tests on the service layer.

- **Phase 0 — Foundations (setup).** Install Go. docker-compose (Postgres/Redis/MinIO). Skeleton repo with the folder structure, config loading, structured logging (slog), graceful shutdown, `/healthz`, goose migrations wired, one Vite React app that calls the API. *Verify: `docker compose up` + a health check returns 200; React shows "connected".*

- **Phase 1 — Auth & workspaces.** Email/password + JWT (magic-link slot stubbed). Create workspace, membership/roles. *Verify: sign up, log in, create a workspace; unit tests on AuthService pass.*

- **Phase 2 — Pages & blocks (single-user).** The block data model, CRUD for pages and blocks, the block tree, ordering via fractional index. *Verify: create a page, add/edit/delete/reorder blocks via API + a basic UI.*

- **Phase 3 — The editor.** BlockNote integrated: rich text, all core block types, slash commands, drag-and-drop. Persists to our blocks API. *Verify: edit a page in the browser, reload, content persists.*

- **Phase 4 — Real-time collaboration.** Yjs + WebSocket sync + Redis pub/sub. Multi-cursor, presence. *Verify: two browser windows edit the same page live.*

- **Phase 5 — AI (inline + sidebar + agent).** OpenAI adapter, inline transforms, sidebar chat, the action-taking agent (tool calling), image generation via Asynq jobs. *Verify: highlight text → improve it; ask the agent to "add a heading and a to-do list" and watch it happen.*

- **Phase 6 — Collaboration features.** Comments, mentions, notifications. Sharing within workspace. *Verify: comment + @mention produces a notification.*

- **Phase 7 — DB tables & templates** (your must-haves). Database-blocks (table view), templates. *Verify: create a table, add rows, save a page as a template.*

- **Phase 8 — Hardening.** Prometheus metrics, rate limiting, full test pass, deploy to Fly.io/Railway. *Verify: app is live on a URL with a dashboard.*

> Nice-to-haves parked for later: Markdown import/export, kanban/calendar views, RAG/semantic search (pgvector ready), offline/local-first, public page sharing, OAuth.

---

## 9. ⚠️ Decisions I need from you before Phase 0

1. **Editor framework — important.** Notion built its *own* editor (huge effort, years of work). I do **not** recommend building from scratch. My pick is **BlockNote** (block-based, slash menu, drag-drop, Yjs-ready — closest to Notion with least work). Alternatives: raw **TipTap** (more control, more work) or **Lexical** (Meta's, powerful, steeper). **OK to go with BlockNote?**
2. **AI provider.** You said OpenAI. Just confirming we're using **OpenAI** (not Claude) — fine by me; I'll wrap it behind an adapter so we could swap later. **Confirm?**
3. **Go is not installed** (you listed Docker + Node only). Phase 0 step 1 = install Go (via Homebrew). **OK?**
4. **Web framework.** You said "whatever large-scale apps use." Both **chi** and **Gin** are used at scale. I recommend **chi** because it's plain `net/http` (you learn real Go, not a framework's magic). **OK with chi**, or do you specifically want Gin?
5. **Scope sanity check.** This is genuinely a large build (real-time collab + AI agent are each hard). The phased plan means you'll have something impressive on your resume **after Phase 3–4**, well before "everything." **Are you good with this incremental approach?**

Once you answer these 5, I'll start **Phase 0** and we build the skeleton together — with "why" comments and Go-concept notes throughout.
