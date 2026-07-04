# 📓 CONTEXT.md — Running Project Log

> **The single source of truth for "where are we and what happened."**
> Every working session: read this first (after `HANDOFF.md`), then **append a session
> entry at the bottom** before finishing. Keep `PLAN.md` checkboxes in sync too.
> This file records *state + decisions + history*. It does not duplicate the design
> docs (`ARCHITECTURE.md`, `EDITOR.md`) or the task list (`PLAN.md`).

---

## Current state (update this section in place)

**Active phase:** 3 — Editor UX (in progress)

| Phase | Status |
|---|---|
| 0 — Foundations | ✅ done |
| 1 — Auth & workspaces | ✅ done (backend + frontend forms) |
| 2 — Pages & blocks op pipeline | ✅ done (6/6 service tests) |
| 3 — Editor UX | 🔨 in progress |
| 4–8 | not started |

**What works right now:** register/login → create workspace → create page → edit in a
block editor (paragraph, headings, lists, todo, quote, code, divider), slash menu,
Enter/Backspace block management. Every edit goes through `POST /api/v1/pages/{id}/operations`.

**Phase 3 remaining:** ProseMirror rich text, nesting (indent/outdent),
table/embed blocks. (Image block + MinIO adapter: ✅ done.)

**How to run:** see `README.md` (docker compose up → `go run ./cmd/api` in `backend/` → `npm run dev` in `web/`).

---

## Key decisions (append; never delete — mark superseded instead)

- **D1** (pre-code): whole design locked in `HANDOFF.md` / `ARCHITECTURE.md` / `EDITOR.md`.
  Blocks are rows, clients send ops, server sequences, AI is a synthetic user.
- **D2** (Phase 2): `seq` via `MAX(seq)+1` inside the write transaction — fine single-user;
  Phase 4 upgrades to per-page advisory lock.
- **D3** (Phase 3): text ops sent on blur/Enter + idle debounce, **not** per keystroke.
- **D4** (2026-07-04): changing a block's **type** stays inside the `update_block_property`
  op (`property: "type"`), but the service routes it to the `type` column, not the
  properties JSONB — keeps the op vocabulary at exactly 4 ops.
- **D5** (2026-07-04): drag-and-drop uses native HTML5 drag events (no dnd library) —
  fewer deps, enough for block-level reordering.

## Known issues / debt

- Optimistic updates don't roll back on failed ops (accepted for v1).
- `numbered_list` renders `properties.number` but nothing computes it (always "1.").
- No error toast when an op fails — console only.
- Magic-link login is stubbed (501).
- Page title renders in the doc (Notion-style) but isn't editable — backend has no
  update-page endpoint yet. New pages are created as "Untitled".

---

## Session log (append at the bottom)

### 2026-07-04 — Session 1 (retroactive summary)
- Phases 0–2 built: Go skeleton (hexagonal, chi, slog, goose, graceful shutdown),
  docker-compose (PG/Redis/MinIO), auth (bcrypt + JWT, 5/5 tests), workspaces,
  pages + blocks + `block_operations` op pipeline (6/6 tests).
- Frontend: Vite React TS, register/login, workspace/page screens, block editor v1
  (BlockComponent, SlashMenu, Editor) — commit `ba69422`.

### 2026-07-04 — Session 2
- Created this file; CLAUDE.md now points to it.
- **Bugfix:** slash-menu type change didn't persist (type went into properties JSONB,
  not the `type` column). Service now routes `property: "type"` to new repo method
  `UpdateType` (see D4). Added unit test.
- Drag-and-drop reordering: drag handle per block → `move_block` op with fractional position (D5).
- Debounced text sync: ops fire after 600ms typing idle, plus existing blur/Enter flush.
  Also made the contentEditable blocks truly uncontrolled while focused (frozen initial
  innerHTML) so React re-renders never move the cursor mid-typing.
- New block types rendered: callout, toggle (fold state local; children come with nesting).
- Verified end-to-end via curl: register → workspace → page → insert_block (seq 1) →
  type change (seq 2) → reload shows `type: heading_1`, clean properties. Backend tests 12/12.
- **UI fix:** replaced Vite starter CSS in `index.css` — its `body{display:flex;place-items:center}`
  squeezed the editor into a ~390px strip, and its dark color-scheme made typed text
  white-on-white (only spellcheck squiggles visible). App is light-only for now.
  `App.css` is dead (never imported) — left in place, delete whenever.
- **Bugfix:** "/" survived slash-menu selection (React reuses the DOM node when the new
  type has the same structure, or when picking "Text" = no type change). Editor now has a
  `focusBlock(blockId, clearText)` helper that imperatively wipes + focuses the
  contentEditable — also fixes Enter never moving the cursor to the new block
  (old code focused the non-focusable wrapper div).
- Placeholder hint now shows only on the focused empty block (was on every empty block).
- **Notion-look + dark mode:** all colors moved to CSS variables in `index.css`
  (light/dark palettes, Notion colors); `theme.ts` flips `data-theme` on <html>,
  persisted in localStorage, defaults to OS preference; toggle lives in the sidebar.
  New shared `Sidebar.tsx` (workspaces, pages, new/delete page, logout, theme) mounted
  on BOTH WorkspacePage and EditorPage — page title is now a big in-document heading.
  `Editor` gets `key={pageId}` so sidebar page-switching doesn't reuse stale block state.
- **Slash menu autocomplete:** typing after "/" now filters live ("/code" → Code);
  ↑/↓ navigate, Enter picks (capture-phase document listener so Enter doesn't also
  insert a block), Esc closes, deleting the "/" closes. Highlight follows mouse too.
- Created `GO_INTERVIEW.md` — interview-prep doc: pitch, what-we-built table, every Go
  concept with file references + one-liners, likely Q&A. Complements `learning.md`
  (concepts); update BOTH when new Go concepts land in code (now a CLAUDE.md rule).
- **Image block + storage adapter (Phase 3):** `domain.FileStorage` port →
  `adapter/storage/minio.go` (bucket auto-create + public-READ policy; note: fine for
  v1, private docs need signed-GET later). `FileService` issues presigned upload
  grants (uuid key, image extensions only, 15-min expiry); `POST /api/v1/uploads`.
  Frontend: `api/uploads.ts` (grant → PUT direct to MinIO), image block with upload
  placeholder / img render / hover-× delete; `onToggleTodo` generalized to
  `onSetProperty`. Verified e2e via curl: grant → PUT 200 → public GET 200 → .exe 400.
  Backend tests 14/14; both builds clean.
