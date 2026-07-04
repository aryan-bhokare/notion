# Notion Clone — Requirements Questionnaire

> Fill in your answers under each question. For anything you don't care about yet,
> just write `defaults` and I'll pick the production-standard option and explain why.
>
> My one-line recommended stack (for reference while answering):
> **Modular monolith in Go (chi + clean architecture) + Postgres (with pgvector) + Redis
> + React/TipTap front end + Claude (Anthropic API) for AI, all in docker-compose,
> built as vertical slices with tests.**

---

## A. Product scope & vision

**1.** Is this primarily a **learning project** (depth/quality of architecture matters most) or do you intend to ship it to real users eventually?
> i am making it for learning purpose but this would be added in my resume so if we can ship it to users that would also be helpful someday should be scalable from start and should follow top design patterns like it makes sense i would also need list of design patterns that you are going to use

**2.** Single-player first (personal notes) or **multiplayer/team workspaces** from day one?
> multiplayer from day one should be collaborative 

**3.** What's the **MVP feature set** you'd be happy demoing in ~2 months?
> umm good ui, scalable architecture, good codebase, collaborative working, Ai agent which can edit with us add image(generate). 

**4.** Which Notion features are **must-have** vs. nice-to-have? (databases/tables, kanban, calendars, templates, comments, sharing, etc.)
> db tables templates comments sharing must have others are nice to have but include in plans

**5.** Do you want **real-time collaborative editing** (live multi-cursor) or is single-user-editing-at-a-time okay for v1?
> real-time collaborative editing

**6.** Web only, or also **mobile/desktop** apps eventually?
> web only for now

**7.** Who is the target user — you/personal, small teams, or enterprise scale?
> enterprise scale

**8.** What does **"scalable"** mean to you concretely — 1k users? 100k? Or more "clean architecture that *could* scale"?
> clean architecture that *could* scale

---

## B. The editor & document model

**9.** True **block-based** editor (every paragraph/heading/image is a block) or simpler rich-text/Markdown for v1?
> use what notion uses underhood https://www.notion.com/blog/data-model-behind-notion read this or ask me a downloaded html for it

**10.** Editor framework preference — **TipTap / Lexical / ProseMirror / BlockNote** or scratch? (Recommend: don't build from scratch.)
> what notion uses?

**11.** How deeply nested should blocks be? (toggles in toggles in columns, etc.)
> whatever notion uses

**12.** Do you want **slash commands** (`/heading`, `/table`)?
> yes

**13.** Drag-and-drop block reordering — v1 or later?
> now

**14.** Essential block types? (text, headings, lists, to-do, code, image, table, embed, divider…)
> all

**15.** Do you want **Markdown import/export**?
> nice to have

**16.** Offline / local-first editing — care about it, or always-online is fine?
> for now always online

---

## C. AI features (core to this project)

**17.** What **AI capabilities** do you envision? (write/continue, summarize, Q&A over workspace, autocomplete, translate, generate tables…)
> all

**18.** Do you want **RAG / "chat with your workspace"** (semantic search + answers grounded in your pages)?
> umm for now no 

**19.** Which **model provider**? (Default recommendation: **Claude / Anthropic API**. Any constraint — cost, local models like Ollama?)
> we can use Open AI

**20.** AI as a **sidebar chat**, **inline AI** (highlight → transform), or both?
> both

**21.** **Streaming** responses (token-by-token) required for v1?
> no

**22.** Any **budget sensitivity** on AI API costs that should shape design (caching, smaller models)?
> use smaller models

**23.** Do you want **AI agents** that take actions (create/edit pages, organize content), or just generate text?
> ai agents that take actions

**24.** Should AI have **per-user usage limits / rate limiting** from the start?
> lets think about this later

---

## D. Backend architecture — Go

**25.** **Monolith vs. microservices?** (Recommend modular monolith for v1. Or do you want microservices specifically to learn them?)
> monolith

**26.** **Clean/hexagonal architecture** (domain/usecase/adapter layers)? Confirm yes/no.
> i don't understand

**27.** **API style:** REST, GraphQL, or gRPC? (Lean REST + targeted endpoints for v1.)
> whatever notion uses

**28.** Go web framework: **net/http + chi** (recommended for learning), or Gin/Echo/Fiber?
> whatever is used on large scale apps

**29.** **Dependency injection** style: manual wiring (recommended for learning) vs. framework (wire/fx)?
> explain what both are

**30.** **Automated tests** from the start (unit + integration), TDD-ish workflow okay?
> unit tests from start

**31.** Background jobs (embeddings, email): **worker queue** (Asynq/Redis) or simple goroutines for v1?
> explain each first what are their funtionalities

**32.** Comfort with **Docker / docker-compose** for local dev?
> yes yes

**33.** **Observability** early (structured logging, metrics, tracing) or add later?
> add now but setup should be low efforst

**34.** API **versioning** (`/v1/`) from the start?
> yes

---

## E. Data, storage & infra

**35.** Primary database — default **PostgreSQL**. Any objection?
> no use Postgres

**36.** Block tree storage: **relational** (blocks table w/ parent_id + ordering) vs. **JSONB** documents?
> whatever notion uses

**37.** **Search:** Postgres full-text for v1, or Elasticsearch/Meilisearch? And for semantic search, **pgvector** (in Postgres) vs. dedicated (Pinecone/Qdrant)?
> use pgvector if possible but explain me first

**38.** File/image uploads: local disk (dev) + **S3-compatible** (MinIO local / S3 prod)?
> cool

**39.** Introduce **Redis** (sessions, pub/sub, rate limiting)?
> yes

**40.** Where do you imagine **deploying**? (Single VPS/Docker, Fly.io, Railway, AWS/GCP, Kubernetes?)
> what would be better for scale what notion really uses?

**41.** **DB migrations** tooling from the start (goose / golang-migrate)?
> whichever you think is best

**42.** Multi-tenancy: shared tables with `workspace_id` (recommended) or stricter isolation?
> Multi-tenancy: shared tables with `workspace_id` (recommended)

---

## F. Auth, permissions & collaboration

**43.** **Authentication:** email/password, OAuth (Google/GitHub), magic links — which for v1? JWT vs. session cookies?
> for now use email password, magic links also nice and jwt

**44.** **Permissions model:** workspace-level roles only, or per-page sharing (view/comment/edit)?
> workspace level

**45.** Real-time collab complexity: okay with **CRDTs/OT** (Yjs + sync backend), or defer real-time to a later phase?
> lets see what notion uses

**46.** Need **comments / mentions / notifications**?
> yes

**47.** **Public sharing** (publish a page to a public URL)?
> lets think later

---

## G. Process & learning

**48.** How do you want to **learn Go as we go** — add short "Go concept" explanations when we hit new things (goroutines, channels, interfaces, error handling), beyond in-code "why" comments?
> add short "Go concept" explanations when we hit new things (goroutines, channels, interfaces, error handling)

**49.** **Dev environment:** macOS confirmed. Do you already have Docker, Go, Node installed, or should step 1 be environment setup?
> i have docker node installed 

**50.** How should we **work together** — produce a phased roadmap/architecture doc first for your sign-off, then build one vertical slice at a time? (Strong recommendation.)
> produce a phased roadmap/architecture doc first for your sign-off this

---

### Anything else?
> Free space for constraints, deadlines, things you specifically want to learn, or features I didn't ask about.
