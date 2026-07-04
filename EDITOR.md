# Building the Collaborative Editor — Decisions & Implementation

> The hardest, most interesting part of the project: a block editor that multiple
> humans **and** an AI agent edit at once without corrupting each other.
> It exists because the previous approach (one JSON blob in Redis, read-modify-write)
> hit the **lost-update problem**.
>
> **Design model: server-authoritative block operations** — the same approach
> Notion and Linear ("sync engine") actually use. (We deliberately did *not* pick
> an off-the-shelf CRDT like Yjs — see Decision 2 for the reasoning.)

---

## The core principle

> **Never store-and-overwrite the document. Clients send small semantic operations;
> a central server sequences and persists them; blocks are independent rows so most
> edits never conflict at all.**

Everything below follows from that.

---

## Decision 1 — Block granularity is the load-bearing decision

Every block (paragraph, heading, list item, image, toggle…) is **its own row with its own UUID** and is an independent editable unit. A page is just a **tree of `parent_id` pointers** over blocks.

Why this is the most important decision: because blocks are separate rows, **two people editing different blocks never conflict** — they touch different rows. The whole concurrency problem shrinks to "what happens when two writers hit the *same* block," which is rare and small.

```
pages
blocks(
  id uuid pk, workspace_id, page_id,
  parent_id uuid null,      -- the tree (Notion's "upward pointer")
  type, properties jsonb,   -- per-type flexible data (text, checked, url…)
  position,                 -- fractional index for ordering among siblings
  created_at, updated_at
)
```

---

## Decision 2 — Sync model: server-authoritative operations, NOT a CRDT

Clients never send document state. They send **operations**:
`insert_block`, `update_block_property`, `move_block`, `delete_block`.

The **Go server is the authority**: it receives ops for a page, **sequences** them (assigns a monotonic per-page sequence number), persists them to an append-only log, applies them to the canonical block rows, and **broadcasts the canonical order** back to every client on that page.

### Why this over Yjs/CRDT (an honest reversal of the first draft of this doc)
Notion's founders explicitly chose **OT + server authority over CRDT** because *it's simpler to reason about when you control the server*. Linear does the same. For **our** project the fit is even stronger:
- **Postgres block rows stay canonical and queryable** — no opaque binary blob (the exact thing that burned the old system). Search, the REST API, and AI context just read the `blocks` table.
- **The Go server understands and validates every operation** — better security, and far better for *learning Go* than relaying bytes you can't read.
- **The AI agent is just a synthetic user** (Decision 6) — it emits the same ops through the same pipeline, so AI-vs-user uses the *identical* conflict code as user-vs-user. No separate merge path to get wrong. This is the direct fix for the original AI-clobbering failure.
- It's more genuinely **"build your own editor"** — we hand-roll the op pipeline instead of gluing a library.

CRDTs (Yjs) win when you *can't* trust a central server (offline-first, peer-to-peer, or design canvases like Figma). That's not us.

---

## Decision 3 — Conflict resolution, in layers (easy → hard)

1. **Different blocks** → different rows → **no conflict.** (The common case, free.)
2. **Same block, different properties** → **last-writer-wins per property.** Trivially correct, ship day one.
3. **Same block, same rich-text content, concurrently** → the only genuinely hard case.
   - **v1:** whole-content last-writer-wins (acceptable — same-block text collisions are rare).
   - **Later phase:** **character-level OT scoped to a single block's text.** This is small and bounded (one block), NOT document-wide OT. Notion does exactly this.

> The point: block granularity lets us be **correct everywhere immediately** and defer the genuinely hard 5% (in-block text OT) until the rest works.

---

## Decision 4 — Source of truth & persistence (the old failure point, fixed)

**Old (broken):** Redis held the canonical JSON blob; writers overwrote it → lost updates.
**New:** **Postgres is canonical.** Two structures, no blob:

```
blocks            -- CURRENT materialized state (fast load + SQL queries + search + AI context)
block_operations  -- append-only op log: (page_id, seq, op_type, payload jsonb, actor, created_at)
```

- Every op: assign next `seq` for the page → append to `block_operations` → apply to `blocks`.
- **Loading a page is just `SELECT … FROM blocks WHERE page_id = ?`** — already materialized, no replay.
- The op log gives **ordering, history, and catch-up** for reconnecting clients (send ops since their last `seq`).
- **Snapshots/compaction:** prune very old ops periodically; the `blocks` table is always the live snapshot, so this is housekeeping, not load-critical.

> Mental shift from the old system: **we append immutable, sequenced operations; we never overwrite the whole document.** Concurrent appends can't clobber — there's nothing to clobber.

---

## Decision 5 — The editing surface (open detail for Phase 2/3)

We build the **block tree, slash menu, drag-and-drop, and node rendering by hand** in React/TS — that's the "our own editor" part and the bulk of the learning.

For **rich text *inside* a block** (bold, italic, links, inline code) we'll use a text-editing primitive (**ProseMirror** is the leading candidate) so we don't reinvent caret/selection/IME/paste. Each edit the user makes is translated into one of our **semantic block operations** before it goes to the server.

> Open question to settle in Phase 2/3: per-block ProseMirror instances vs. one surface.
> Not blocking now — the sync model above is independent of this choice.

---

## Decision 6 — The AI agent is a synthetic user (the real fix for the AI problem)

The old AI corrupted docs by reading a stale blob and overwriting it. The fix:

> **The AI emits the same block operations a human would** (`insert_block`, `update_block_property`, …) **through the same server pipeline.**

- The Go agent layer turns the model's tool calls into block ops.
- Those ops get sequenced and merged **exactly like a human's** — so "AI inserts a heading while a user edits a paragraph" just works; both survive (different blocks → no conflict).
- AI-vs-user and user-vs-user are the **same code path**. There is no special merge logic to get wrong — which is precisely where the old system failed.
- With presence/awareness the AI can even appear as a labeled cursor while it works.

---

## Decision 7 — Transport & the Go backend's job

**WebSocket**, with the Go server as the per-page **sequencer + hub**:
1. Receives ops for a page ("room"), assigns the canonical `seq`, persists, applies to `blocks`.
2. **Broadcasts** the canonical op stream to all clients on that page.
3. **Fans out across server instances** via **Redis pub/sub**, so collaboration works with multiple backend servers (horizontal scale).
4. Handles **presence/awareness** (cursors, who's online) on a separate ephemeral channel — not persisted.

Because the server is the single sequencer per page, ordering is unambiguous — the property your founders' OT approach relies on, and what makes this far simpler than CRDT to reason about.

---

## Decision 8 — Reconnection, undo, offline

- **Catch-up:** client remembers its last applied `seq`; on reconnect the server replays ops after that seq (or sends fresh `blocks` if too far behind).
- **Undo:** per-user undo = emit **compensating operations** (insert ↔ delete, etc.) — and because ops are explicit and sequenced, "undo only my own changes" is tractable.
- **Offline:** buffer outgoing ops locally and flush on reconnect (basic resilience; full local-first deferred).

---

## How this maps to the roadmap

- **Phase 2** — `blocks` schema + `block_operations` log + the op types + applying ops to block rows (single-user first). Learn the data + op model.
- **Phase 3** — build the block UX by hand: slash menu, drag-drop, node rendering, all block types, rich text via ProseMirror; every edit becomes an op.
- **Phase 4** — the WebSocket sequencer + Redis fan-out + reconnection/catch-up. **Real-time multi-user lands here**, with property-level LWW conflict handling.
- **Phase 5** — the AI agent emits ops as a synthetic user through the same pipeline.
- **Later** — character-level OT scoped to single-block text; offline buffering.

---

## Summary of decisions

1. **Block granularity** (one row + UUID per block; page = `parent_id` tree) is load-bearing — different blocks never conflict.
2. **Server-authoritative operations**, not a CRDT (matches Notion/Linear; simpler with a trusted server; keeps blocks queryable; no blob).
3. Conflict resolution in layers: different blocks = free; same-block properties = **LWW**; same-block text = **character OT, deferred**.
4. **Postgres canonical:** live `blocks` table + append-only `block_operations` log. Load = read blocks; no replay; no blob.
5. Build the **block UX by hand**; ProseMirror only for in-block rich text (exact integration TBD Phase 2/3).
6. **AI = synthetic user** emitting the same ops → identical merge path → fixes the original AI failure.
7. **WebSocket**, Go server is the per-page **sequencer + hub**; **Redis pub/sub** fans out across instances.
8. Reconnect via op catch-up by `seq`; undo via compensating ops; offline buffering later.
