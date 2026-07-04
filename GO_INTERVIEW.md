# 🎯 GO_INTERVIEW.md — What We Built & How (Interview Prep)

> Everything Go-related we actually did in this project, framed for interviews:
> what you built, where the code is, and how to talk about it.
> Companion to `learning.md` (concept-by-concept explanations) — this file is the
> "tell me about a project" and "how did you do X" ammunition.

---

## 1. The 30-second pitch

> "I built a collaborative Notion-style editor with a Go backend — a modular monolith
> with hexagonal architecture. The interesting part is the data model: instead of
> storing documents as JSON blobs, every block is a database row and every edit is a
> sequenced **operation** (`insert_block`, `update_block_property`, `move_block`,
> `delete_block`) flowing through a single server-side pipeline that writes the block
> table and an append-only op log in one transaction. That design came from a real
> failure: my first attempt used a JSON blob with read-modify-write, and concurrent
> edits — especially an AI agent editing alongside users — kept corrupting data.
> The op pipeline makes human and AI edits the identical code path, and it's what
> real-time collaboration (WebSocket sequencer) plugs into next."

Why this pitch works: it leads with a **failure → redesign** story (interviewers love
those), names a concrete architecture, and shows you know *why*, not just *what*.

---

## 2. What we did, phase by phase (and the "how" for each)

| What we did | How we did it |
|---|---|
| **Go server skeleton** | `cmd/api/main.go`: env config → slog → pgx pool → goose migrations → manual DI → chi router → `http.Server` with timeouts → graceful shutdown via channels + `select` |
| **Infra** | docker-compose: Postgres (pgvector image), Redis, MinIO. Postgres mapped to **5433** because a local install held 5432 |
| **Auth** | bcrypt (cost 12) password hashing; JWT (HS256) issued on register/login; middleware validates and injects `userID` into `context` |
| **Multi-tenancy** | `workspace_id` column on **every** table from the first migration — sharding-ready from day one |
| **Pages & blocks** | Each block = a row (`id, page_id, parent_id, type, properties JSONB, position float8`). Page load = one `SELECT ... ORDER BY position` — no log replay |
| **Operation pipeline** | `BlockService.ApplyOperation`: validate → route by op type → repo writes block row **and** appends to `block_operations` in one transaction, returning a per-page `seq` |
| **Block ordering** | Fractional indexing: append = max+1000, insert-between = midpoint. Moving one block updates one row |
| **Type changes** | `update_block_property{property:"type"}` routes to the `type` column, not the JSONB — keeps the op vocabulary at exactly 4 ops (bug we found & fixed: it used to leak into JSONB and silently not persist) |
| **File uploads** | **Pre-signed URLs**: `FileStorage` port → MinIO adapter (S3 API, so prod-S3 compatible). Server signs a 15-min PUT URL; browser uploads direct to storage — bytes never transit the Go server. Random-UUID keys, image-extension allow-list |
| **Unit tests** | Service layer tested against **fake in-memory repos** (no DB): 14 tests, black-box style (`package service_test`) |
| **Frontend** | React + TS, hand-built block editor (contentEditable, slash menu with autocomplete, drag-and-drop → `move_block`, debounced text sync), Notion-like UI with CSS-variable theming + dark mode |

**Deliberately deferred** (say this proactively — it shows judgment): character-level
OT/CRDT for same-block text, RAG/semantic search, offline mode. Deferring the hard
parts until the foundation works is a *feature* of the plan, not a gap.

---

## 3. Go concepts we used — where, and the interview one-liner

### Concurrency (the ones interviewers always probe)

**Goroutines** — `cmd/api/main.go:91`
```go
go func() {
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        serverErr <- err
    }
}()
```
The HTTP server runs in a goroutine so `main` stays free to wait for shutdown signals.
One-liner: *"Goroutines are cheap (KB stacks, multiplexed onto OS threads by the
runtime scheduler), so 'run the server in the background' is one keyword, not a
thread-pool ceremony."*

**Channels** — `main.go:90,98`
```go
serverErr := make(chan error, 1)          // buffered: sender never blocks
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
```
One-liner: *"Channels are typed pipes between goroutines. I used buffered size-1
channels so a send can't block if nobody is receiving yet — the classic pattern for
error/signal reporting."*

**`select`** — `main.go:101`
```go
select {
case err := <-serverErr:   // server crashed
case sig := <-quit:        // Ctrl-C / SIGTERM — begin graceful shutdown
}
```
One-liner: *"`select` blocks until any channel is ready — it's how Go multiplexes
events without callbacks. Here: whichever comes first, a server error or a shutdown
signal, wins."*

**Graceful shutdown** — `main.go:109-116`
```go
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
srv.Shutdown(shutdownCtx) // stop accepting; drain in-flight requests, max 10s
```
One-liner: *"On SIGTERM we stop accepting new connections but let in-flight requests
finish, bounded by a 10s context. Kubernetes/Fly send SIGTERM before SIGKILL — this
is what makes deploys zero-drop."*

**`sync.Mutex`** — test fakes (`internal/service/block_test.go`)
```go
type fakeBlockRepo struct {
    mu     sync.Mutex
    blocks map[uuid.UUID]*domain.Block
}
```
One-liner: *"Maps in Go aren't concurrency-safe; the fake repo locks around every
access. Real answer to 'mutex vs channels': share memory with locks for simple state,
use channels for ownership transfer and pipelines — Phase 4's WebSocket hub will use
channels."*

### Language & design

**Interfaces (implicit satisfaction) = ports** — `internal/domain/block.go`
```go
type BlockRepository interface {
    Insert(ctx context.Context, block *Block, actorID uuid.UUID) (int64, error)
    // ...
}
```
No `implements` keyword — any type with the methods satisfies it. The service depends
on this interface; Postgres repo and the test fake both satisfy it.
One-liner: *"Interfaces belong to the consumer in Go. My service defines what it
needs; the adapter satisfies it. That's dependency inversion, and it's why my service
tests run in milliseconds with no DB."*

**Struct embedding** — `internal/service/jwt.go`
```go
type claims struct {
    UserID uuid.UUID `json:"uid"`
    jwt.RegisteredClaims        // embedded: claims gets ExpiresAt, IssuedAt, etc.
}
```
One-liner: *"Go has composition, not inheritance — embedding promotes the inner
type's fields/methods onto the outer type."*

**Closures as middleware** — `internal/adapter/http/middleware/auth.go`
```go
func Authenticate(jwtSecret string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // validate JWT, then:
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```
One-liner: *"Middleware is just a function that wraps a handler — the closure
captures the secret. chi chains these with `r.Use()`. No framework magic, it's plain
`net/http`."* (Also why we chose **chi over Gin**: chi handlers ARE `http.Handler`.)

**`context.Context`** — everywhere; two distinct uses:
1. **Cancellation/deadlines**: first param of every service/repo method; DB queries
   die when the client disconnects. Startup uses `context.WithTimeout` for the DB connect.
2. **Request-scoped values**: auth middleware does `context.WithValue(ctx, userIDKey, userID)`
   with an **unexported key type** (`type ctxKey string`) to prevent cross-package collisions.

**Error handling** — `internal/domain/errors.go`, `handler/respond.go`
```go
return fmt.Errorf("insert block: %w", err)   // wrap with context, keep the chain
errors.Is(err, domain.ErrNotFound)           // check anywhere up the stack
```
Sentinel errors (`ErrNotFound`, `ErrEmailTaken`, `ErrInvalidCredentials`,
`ErrBadRequest`) are defined in `domain`; one `writeError` function maps them to HTTP
codes so status logic lives in exactly one place.
One-liner: *"Errors are values. I wrap with `%w` at each layer for a readable chain
('page: get block: not found') and match with `errors.Is` at the edge."*

**`defer`** — every repo write (`internal/adapter/postgres/block_repo.go`)
```go
tx, err := r.pool.Begin(ctx)
defer tx.Rollback(ctx)   // no-op if Commit already succeeded
```
One-liner: *"defer runs on every return path including panics — rollback-by-default
makes 'forgot to rollback' impossible."*

**Pointers for optionality** — `ParentID *uuid.UUID` (nil = top-level block),
`Position *float64` in the insert payload (nil = append at end).

**`internal/` package** — code under `internal/` can't be imported by other modules;
the compiler enforces the architecture boundary.

**`json.RawMessage`** — `service/block.go`: the op payload stays raw bytes until we
know the op type, then decodes into the right struct. Deferred decoding.

**slog (structured logging)** — `main.go`: JSON handler in prod, text in dev, chosen
by env. Key-value pairs (`slog.Info("server starting", "port", cfg.Port)`) instead of
string formatting — machine-parseable in prod.

### Storage & security

**pgx over `database/sql`** — native Postgres driver: UUID/JSONB without adapters,
`pgxpool` connection pooling, no reflection-based scanning.

**Transactions as the consistency guarantee** — every write mutates `blocks` (read
model) AND appends to `block_operations` (write log) in one tx. Crash between them is
impossible — both roll back. This is a lightweight **CQRS/event-sourcing hybrid**:
log for history/catch-up, table for O(1) reads. (Load never replays the log.)

**Sequence numbers** — `MAX(seq)+1` inside the transaction, per page. Fine
single-user; the documented Phase-4 upgrade is a per-page **advisory lock** (know
this term!) once concurrent writers exist.

**bcrypt** — cost 12, random salt per hash (`service/auth.go`). Login maps
"user not found" → `ErrInvalidCredentials` so responses don't reveal whether an
email is registered (user-enumeration defense).

**JWT (HS256)** — minimal claims (just user ID + expiry). `ParseToken` checks the
signing method to block **algorithm-confusion attacks** (a token claiming `alg:none`
or RS256 is rejected before signature verification). Stateless: any server instance
can validate — no session store.

**`http.MaxBytesReader`** — request bodies capped at 1 MB in `decodeJSON`
(memory-exhaustion defense).

**goose migrations** — SQL files with `-- +goose Up/Down` markers, tracked in a
version table, run idempotently at startup.

**Pre-signed uploads** — `internal/adapter/storage/minio.go` + `service/file.go`.
One-liner: *"The server signs a short-lived PUT URL; the browser uploads straight to
object storage. Bytes never transit my API — no double bandwidth, no goroutine held
open for the transfer. Keys are random UUIDs (the user's filename is untrusted input
and gets dropped), extensions are allow-listed, and the bucket is public-read but
signature-gated for writes."* Bonus point: MinIO speaks the S3 API, so the adapter is
prod-S3 compatible — only config changes.

### Testing

**Black-box tests** — `package service_test` (not `service`): tests use only the
exported API, like a real caller.
**Fakes over mocks** — hand-written in-memory repos satisfying the domain interfaces;
no mocking framework, no DB. 14 tests cover: register/login happy + sad paths, op
insert/update/delete, seq monotonicity, unknown op type, page-not-found, the
type-change-hits-the-column regression, and upload-grant key generation + extension
rejection (against a fake `FileStorage`).
One-liner: *"I test the service layer against fakes because that's where the logic
lives; the repo is mostly SQL that integration tests will cover later."*

---

## 4. Questions this project will trigger — and strong answers

**"Why not store the document as JSON?"**
Lost updates. Two writers read v1, both write their own v2 — one edit vanishes. My
first attempt did exactly this and the AI agent (slow read → big write of stale
state) corrupted docs constantly. Rows + ops make conflicts *granular*: different
blocks never conflict; same-block conflicts resolve per-property (LWW now, OT later
only for in-block text).

**"How do you order blocks without renumbering?"**
Fractional indexing — position is a float; insert-between = midpoint. One row changes
per move. Follow-up they may ask: repeated midpoint insertion exhausts float
precision (~50 splits) → the fix is occasional position rebalancing, which the op
model makes easy (it's just `move_block` ops).

**"How will real-time work?" (Phase 4 — know the plan)**
WebSocket per page; the server is the **sequencer** — it assigns `seq`, persists,
then broadcasts ops in canonical order. Clients track last-applied `seq`; reconnect =
"give me ops after seq N" (or a fresh block list if too far behind). Redis pub/sub
fans out across server instances. The op log already exists, so catch-up is a range
query.

**"How does the AI edit documents?" (Phase 5 — the headline)**
The agent is a **synthetic user**: its function-calling tools ARE the same four
operations, applied via the same `ApplyOperation` + auth path as humans. No second
write path = the AI cannot corrupt state in any way a human couldn't.

**"Why a monolith?" / "Why not microservices?"**
One deployable, one DB, visible wiring — but modular boundaries (domain/service/
adapter) so it *could* split later. The sharding story is `workspace_id` on every
table, not service decomposition. Premature microservices would be resume-driven
development.

**"What would you do differently / what's the tech debt?"**
Honest list: `MAX(seq)+1` needs an advisory lock under concurrency; optimistic UI
updates don't roll back on failed ops; no rate limiting yet (Phase 8); JWT in
localStorage is XSS-exposed — httpOnly cookies are the hardening step; magic-link
login is stubbed.

---

## 5. Where to look before an interview

- `backend/cmd/api/main.go` — goroutines/channels/select/shutdown/DI in 100 lines. **Reread this file; it's the densest Go showcase.**
- `backend/internal/service/block.go` — the op pipeline (the system-design story)
- `backend/internal/adapter/postgres/block_repo.go` — transactions + op log
- `backend/internal/adapter/http/middleware/auth.go` — middleware + context values
- `backend/internal/service/block_test.go` — fakes + interface satisfaction
- `learning.md` — deeper per-concept notes
- `EDITOR.md` — the collaboration design (sequencer, LWW, catch-up)
