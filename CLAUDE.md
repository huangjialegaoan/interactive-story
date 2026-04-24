# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Interactive branching story app (互动故事工坊). Readers play through branching narratives with text + images, make choices leading to different endings (good/bad/neutral), then share their journey as a comic strip (连环画). Two roles: admin (manages stories, uses AI to generate content) and reader (plays stories, shares results).

## Tech Stack

- **Backend**: Go 1.25+, Gin, sqlx + MySQL, go-redis/v9, golang-jwt/v5, bcrypt
- **Frontend**: Vue 3, Vite, TypeScript, Pinia, Tailwind CSS v4, @vue-flow/core (graph editor), html2canvas (comic export), axios
- **Infra**: Docker Compose (MySQL 8 + Redis 7 + backend + nginx frontend)

## Commands

### Backend (run from `backend/`)
```bash
go build ./...                    # compile check
go run ./cmd/server               # start server (needs MySQL + Redis)
```

### Frontend (run from `frontend/`)
```bash
npm run dev                       # dev server (port 5173, proxies /api to :8080)
npm run build                     # type-check + production build
```

### Docker (run from repo root)
```bash
docker-compose up                 # full stack: MySQL + Redis + backend(:8080) + frontend(:3000)
```

### Database
Migrations are in `backend/migrations/` and auto-applied by Docker entrypoint. Manual setup requires running the SQL files in order against MySQL.

Default admin credentials: `admin` / `admin123`

## Architecture

### Backend (`backend/`)

Layered architecture with manual dependency injection (no DI framework):

```
cmd/server/main.go        → wires repos → services → handlers → router
internal/
  app/                    → config (env-based) + DB/Redis factories
  domain/                 → structs + request/response types (json + db tags)
  repository/             → MySQL implementations via sqlx (interfaces defined alongside)
  service/                → business logic (story, play, comic, auth, generation)
  handler/                → Gin HTTP handlers
  middleware/             → JWT auth (AuthRequired + AdminRequired)
  router/                 → Gin engine setup, CORS, route groups
pkg/
  httputil/               → Success/Error/Paginated JSON helpers
  llmclient/              → LLM interface + OpenAI-compatible impl
  imageclient/            → Image generation interface + OpenAI DALL-E impl
```

**Key wiring**: `router.NewEngine()` takes all handlers + `authSvc` for middleware. Admin routes (write operations, generation) are protected; story reads, play, and comic are public.

**SSE streaming**: GenerationService holds a `map[int64]map[chan GenerationEvent]struct{}` subscriber map with RWMutex. `broadcast()` sends to all subscribers for a story. The generation handler uses `c.Stream()` with `c.Render()` for SSE.

**Image generation**: Concurrent with semaphore goroutine pool (max 3). Each goroutine calls `img.GenerateImage()` and updates the node in DB.

**Story graph**: Adjacency list pattern — `story_nodes` + `story_choices` tables. Bulk upsert nodes, bulk replace choices (delete-all-then-insert in transaction). Terminal nodes detected by having zero outgoing choices.

**Ending types**: LLM prefixes narratives with `[GOOD]`/`[BAD]`/`[NEUTRAL]`. `generation_service.go` strips prefixes and stores `ending_type` in node metadata JSON. `play_service.go` reads metadata to determine ending type.

### Frontend (`frontend/`)

```
src/
  composables/
    useApi.ts             → axios wrapper with Bearer token interceptor + 401 redirect
    useSSE.ts             → EventSource wrapper for generation progress
  stores/                 → Pinia stores (auth, story, generation)
  types/index.ts          → all TypeScript interfaces
  router/index.ts         → routes + beforeEach auth guard
  views/
    admin/                → Login, StoryList, StoryEdit
    reader/               → Library, Play, ComicView
  components/
    admin/                → GraphCanvas (@vue-flow), NodeEditor, ChoiceEditor, GenerationPanel
    reader/               → StoryPlayer, ChoiceList, ComicStrip, ComicPanel, ShareDialog
```

**Vite dev server** proxies `/api` to `http://localhost:8080`. Tailwind v4 uses `@import "tailwindcss"` in CSS (not `@tailwind` directives).

**Auth flow**: Login stores JWT in localStorage. `useApi` interceptor attaches `Authorization: Bearer <token>` to every request. Router guard checks token for admin routes and fetches `/auth/me` to verify admin role.

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/auth/login` | - | Login |
| POST | `/api/v1/auth/register` | - | Register (reader role) |
| GET | `/api/v1/auth/me` | Bearer | Current user |
| GET/POST/PUT/DELETE | `/api/v1/stories[/:id]` | Admin (writes) | Story CRUD |
| GET/PUT | `/api/v1/stories/:id/nodes` | Admin (PUT) | Node graph |
| POST | `/api/v1/stories/:id/generate` | Admin | Start AI generation |
| GET | `/api/v1/stories/:id/generate/stream` | Admin | SSE progress |
| POST | `/api/v1/play/:storyId/start` | - | Start play session |
| POST | `/api/v1/play/:sessionId/choice` | - | Make a choice |
| GET | `/api/v1/play/:sessionId` | - | Session state |
| GET | `/api/v1/play/:sessionId/comic` | - | Comic strip data |

## Environment Variables

Backend config via env vars (see `internal/app/config.go`):
`PORT`, `DB_DSN`, `REDIS_ADDR`, `JWT_SECRET`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `IMAGE_BASE_URL`, `IMAGE_API_KEY`, `IMAGE_MODEL`
