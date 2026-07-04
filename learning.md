# Go Concepts & Backend Decisions — Notion Clone

A running reference. Every concept that appeared in the codebase is explained here.
Read alongside the code — the code shows the *what*, this file shows the *why*.

---

## Go Fundamentals

### Packages & Modules
```go
// go.mod declares the module name — this is the import prefix for every file in the project.
module github.com/aryan/notion

// Every .go file declares which package it belongs to.
// Files in the same package share all unexported identifiers.
package service
```
- **Rule:** one package per directory. Package name = directory name (by convention).
- **Imports** reference the full module path: `"github.com/aryan/notion/internal/domain"`.

---

### Exported vs Unexported
```go
type blockService struct { ... }   // lowercase = package-private (unexported)
type BlockService struct { ... }   // uppercase = exported (visible to other packages)
func (s *BlockService) Apply() {} // uppercase method = exported
```
- Go has no `public`/`private` keywords. A capital letter is the switch.

---

### Structs & Methods
```go
// A struct is a named collection of fields. Go has no classes.
type Block struct {
    ID       uuid.UUID
    Position float64
}

// A method is a function with a "receiver" — the struct it belongs to.
// *Block means a pointer receiver — changes to b inside the method affect the original.
func (b *Block) SetPosition(p float64) {
    b.Position = p
}
```

---

### Interfaces — Implicit Satisfaction
```go
// The interface declares what methods a type must have.
type BlockRepository interface {
    Insert(ctx context.Context, b *Block, actorID uuid.UUID) (int64, error)
    GetByID(ctx context.Context, id uuid.UUID) (*Block, error)
}

// Any struct that has these methods automatically satisfies BlockRepository.
// No "implements" keyword. The compiler checks it at assignment time.
type BlockRepo struct { pool *pgxpool.Pool }
func (r *BlockRepo) Insert(...) {}   // ✅ satisfies the interface
func (r *BlockRepo) GetByID(...) {}  // ✅
```
**Why we use this:** The service layer depends on the *interface*, not the concrete Postgres struct.
In tests we swap in a `fakeBlockRepo` with no database. In production, the real repo goes in.
This pattern is called **Dependency Inversion** (the D in SOLID).

---

### Multiple Return Values & Error Handling
```go
// Go functions can return multiple values. By convention the last value is error.
func getUser(id string) (*User, error) {
    if id == "" {
        return nil, errors.New("id required")   // return zero-value + error
    }
    return &User{ID: id}, nil                   // success: return value + nil error
}

// Caller must handle the error explicitly — Go has no exceptions.
user, err := getUser("abc")
if err != nil {
    // handle it — log, return up, or wrap
    return fmt.Errorf("get user: %w", err)      // %w wraps for errors.Is()
}
```
**Why no exceptions:** Forces every error to be handled at the call site.
Silent failures are nearly impossible.

---

### Error Wrapping with `%w`
```go
// fmt.Errorf with %w wraps the original error.
// Callers can check the chain with errors.Is().
return fmt.Errorf("insert block: %w", err)

// Later, in the HTTP handler:
errors.Is(err, domain.ErrNotFound)  // true even if wrapped multiple layers deep
```

---

### Sentinel Errors
```go
// Sentinel errors are package-level named error values.
// They let different layers communicate meaning without depending on each other.
var ErrNotFound = errors.New("not found")

// Service returns it:
return nil, domain.ErrNotFound

// HTTP handler checks it:
if errors.Is(err, domain.ErrNotFound) {
    writeJSON(w, 404, ...)
}
```

---

### Pointers
```go
var x int = 5
p := &x        // p is a *int (pointer to x)
*p = 10        // dereference — changes x through the pointer

// In Go, pass a pointer when:
// 1. The function needs to mutate the value
// 2. The struct is large and copying would be expensive
// 3. You need to express "optional" (nil pointer = absent)

var parentID *uuid.UUID   // nil = "no parent"
if hasParent {
    id := uuid.New()
    parentID = &id        // point to the value
}
```

---

### `context.Context`
```go
// Context carries deadlines, cancellation signals, and request-scoped values
// (like the authenticated user ID) across API boundaries.
// It is always the first parameter by convention.
func (s *BlockService) Insert(ctx context.Context, ...) {}

// In our auth middleware:
ctx = context.WithValue(ctx, ctxKey("userID"), userID)

// In the handler:
userID, ok := middleware.UserIDFromCtx(r.Context())
```
**Why:** If a client disconnects, `ctx.Done()` fires and all downstream DB queries cancel,
freeing connections immediately instead of running to completion for nobody.

---

### `defer`
```go
tx, err := pool.Begin(ctx)
defer tx.Rollback(ctx)   // runs when the function returns, even on panic

// ... do work ...

tx.Commit(ctx)           // if this succeeds, Rollback() is a no-op (already committed)
// if anything above returns early with an error, Rollback() fires automatically
```
**Why the pattern works:** `Rollback()` on an already-committed transaction is safe and returns an error we can ignore.
This eliminates the "forgot to rollback on error" bug class.

---

### Goroutines & `sync.Mutex` (in tests)
```go
// A goroutine is a lightweight thread. go func() starts one.
// The fake repos in tests use a mutex because the test might call methods concurrently.
type fakeBlockRepo struct {
    mu     sync.Mutex
    blocks map[uuid.UUID]*domain.Block
}

func (r *fakeBlockRepo) Insert(...) {
    r.mu.Lock()        // acquire the lock — blocks other goroutines
    defer r.mu.Unlock() // release when done, even on panic
    r.blocks[b.ID] = b
}
```

---

## Architecture Decisions

### Hexagonal / Clean Architecture
```
domain/         ← Pure types + interfaces. Zero dependencies on DB, HTTP, or anything external.
service/        ← Business logic. Depends only on domain interfaces, not concrete implementations.
adapter/        ← Concrete implementations: Postgres repos, HTTP handlers, etc.
cmd/api/main.go ← Wires everything together (Dependency Injection by hand).
```
**Why:** You can swap Postgres for another database by writing a new adapter — the service layer never changes.
Tests only need fake adapters, no real DB.

---

### Manual Dependency Injection (in `main.go`)
```go
// We wire the layers by hand: repo → service → handler
userRepo      := postgres.NewUserRepo(pool)
authSvc       := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpHours)
authHandler   := handler.NewAuthHandler(authSvc)
```
**Why not a framework (wire/fx):** Manual wiring is easy to read and debug.
You see the full dependency graph at a glance. No magic.

---

### Server-Authoritative Block Operations
Every edit is a named, sequenced operation, not a full document overwrite.
```
Client sends:   { op_type: "update_block_property", payload: { block_id, property, value } }
Server does:    1. Validate op
                2. Mutate `blocks` table (the read model)
                3. Append to `block_operations` (the write log)
                4. Return { seq: N }
```
**Why not store the doc as one JSON blob:**
- Two clients editing at the same time → last write wins → data loss
- AI editing + user editing → one clobbers the other
- No history, no debugging, no audit trail
With ops: every change is recorded, sequenced, and atomic.

---

### Blocks as Rows, Not Blobs
```sql
-- Every block is its own row with a UUID.
-- A "page" is just a query: SELECT * FROM blocks WHERE page_id = $1 ORDER BY position
CREATE TABLE blocks (
    id          UUID PRIMARY KEY,
    page_id     UUID REFERENCES pages(id),
    parent_id   UUID REFERENCES blocks(id),   -- nil = top-level
    type        TEXT,
    properties  JSONB,                         -- per-type data only
    position    FLOAT8                         -- fractional indexing
);
```
**Why JSONB for properties:** Block types differ (paragraph has text, todo has checked, image has url).
The structural fields (parent, position) are real columns because the DB needs to query them.
Only the variable per-type data goes in JSONB.

---

### Fractional Indexing for Block Order
```
Initial:   A=1000, B=2000, C=3000
Insert between A and B:  new position = (1000 + 2000) / 2 = 1500
Result:    A=1000, new=1500, B=2000, C=3000
```
**Why not integers (1, 2, 3...):** Inserting between two items would require updating ALL subsequent positions.
With floats, only the moved/inserted block changes. One UPDATE instead of N.

---

### DB Transactions for Every Write Op
```go
// Every block write does exactly TWO things atomically:
tx.Exec("UPDATE blocks SET ...")           // mutate the read model
tx.Exec("INSERT INTO block_operations ...") // append to the write log
tx.Commit()
```
If the process crashes between the two, both roll back. The two tables are always in sync.

---

### JWT Authentication
```
Login → server signs a JWT with the user's ID + expiry
Client stores JWT in localStorage
Every protected request: Authorization: Bearer <token>
Middleware validates signature + expiry → puts userID in context
```
**Why stateless JWT (not sessions):** No server-side session store needed.
Any server in the cluster can validate the token.

---

### `pgx` vs `database/sql`
We use `pgx/v5` (the native Postgres driver) instead of Go's standard `database/sql`.
- Supports PostgreSQL-specific types (UUID, JSONB, arrays) without extra scanning
- Faster: avoids reflection-heavy generic scanning
- `pgxpool.Pool` manages a connection pool automatically

---

### Pre-signed Uploads (Object Storage Adapter)
```
Browser                    Go server                     MinIO/S3
   │  POST /uploads {name}     │                            │
   │──────────────────────────▶│  sign URL (secret key)     │
   │◀── {upload_url, file_url} │                            │
   │  PUT file bytes ──────────────────────────────────────▶│
   │  (signature checked by MinIO — server never sees bytes)│
```
```go
// The port (domain/storage.go) — consumer-defined interface again:
type FileStorage interface {
    PresignUpload(ctx context.Context, key string, expiry time.Duration) (string, error)
    PublicURL(key string) string
}
// The adapter (adapter/storage/minio.go) satisfies it with the MinIO SDK.
// MinIO speaks the S3 API → the same adapter works on AWS S3 in prod.
```
**Why presigned instead of uploading through the server:** the file would cross the
network twice (browser→Go→MinIO) and occupy a request goroutine for the whole
transfer. A signed URL costs microseconds and the bytes go direct.
**Security details:** object key = random UUID + extension (user's filename is
untrusted input — dropped entirely); extension allow-list (images only); 15-min URL
expiry; bucket is public-READ only (uploads still need a signature).

---

### `goose` Migrations
```sql
-- +goose Up          ← required prefix (note the plus sign!)
CREATE TABLE blocks (...);

-- +goose Down        ← roll back this migration
DROP TABLE blocks;
```
Migrations are SQL files in `/migrations/`. `goose` tracks which have run in a `goose_db_version` table.
Run once at startup in `config/migrations.go`. Safe to call on every restart — already-run migrations are skipped.

---

### Port 5433 (not 5432)
```yaml
# docker-compose.yml
ports:
  - "5433:5432"   # host:container
```
A local Postgres was already occupying 5432. We mapped the Docker container to 5433.
The `.env` DATABASE_URL uses port 5433 to match.

---

## Common Patterns We Use

| Pattern | Where | Why |
|---|---|---|
| `defer tx.Rollback()` | Every repo write method | Automatic rollback on any return path |
| `errors.Is(err, domain.ErrX)` | HTTP handler | Map domain errors to HTTP status codes without string matching |
| `fmt.Errorf("context: %w", err)` | Service + repo | Wrap errors with context while preserving the original for `errors.Is` |
| `context.WithValue` + typed key | Auth middleware | Pass userID through the request without global state |
| Interface + fake in tests | All service tests | Fast unit tests with no real DB or network |
| `json.RawMessage` for payload | `OperationInput` | Defer JSON decoding until we know which op type it is |
