# ConvertX — Staff Engineer Blueprint
## A Local-First, Self-Hostable Alternative to FreeConvert.com

> **Target Audience**: Junior Engineer building this independently
> **Philosophy**: Desktop-first (macOS), cloud-deployable as a monolithic Docker container

---

## 1. Executive Summary

**ConvertX** is a cross-platform file conversion suite prioritizing the **macOS desktop experience** via Wails, while remaining deployable as a single monolithic Docker container for browser-based cloud processing.

| Requirement | Decision |
|-------------|----------|
| **Desktop Runtime** | Wails v2 (Go backend + React frontend) |
| **Cloud Runtime** | Same Go backend served over HTTP with embedded React SPA |
| **Frontend** | React 18 + TypeScript + TailwindCSS |
| **Database** | SQLite (embedded locally, file-backed in Docker) |
| **Auth (Cloud)** | JWT + bcrypt, SQLite-backed users table |
| **Job Processing** | In-memory priority queue (local) / SQLite-backed queue (Docker) |
| **File Storage** | OS temp dir (local) / Docker volume (cloud) |
| **Conversion Engine** | FFmpeg (media) + ImageMagick (images) + Pandoc/LibreOffice (docs) + qpdf/pdftotext (PDFs) |

---

## 2. Architecture Overview

### 2.1 Dual Runtime Strategy

**One codebase, two runtimes**:

```
┌─────────────────────────────────────────────────────────┐
│                    CONVERTX CORE                         │
│  ┌──────────────┐  ┌─────────────────────────────────┐  │
│  │   Wails App  │  │      HTTP Server (Chi/Echo)     │  │
│  │  (macOS .app)│  │      (Docker / VPS / EC2)       │  │
│  │              │  │                                 │  │
│  │  ┌────────┐  │  │  ┌────────┐    ┌────────────┐  │  │
│  │  │ React  │  │  │  │ React  │───▶│ Static File│  │  │
│  │  │   SPA  │  │  │  │  SPA   │    │   Server   │  │  │
│  │  └───┬────┘  │  │  └───┬────┘    └────────────┘  │  │
│  │      │       │  │      │                          │  │
│  │  Wails Bridge│  │    HTTP/REST                     │  │
│  │      │       │  │      │                          │  │
│  │  ┌───▼────┐  │  │  ┌───▼────┐                     │  │
│  │  │ Go Core│  │  │  │ Go Core│                     │  │
│  │  │API+Jobs│  │  │  │API+Jobs│                     │  │
│  │  └───┬────┘  │  │  └───┬────┘                     │  │
│  │      │       │  │      │                          │  │
│  │  SQLite DB   │  │  SQLite DB                     │  │
│  │  (App Bundle)│  │  (/data/ in volume)              │  │
│  └──────────────┘  └─────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

**Key Principle**: The Go backend exposes the exact same service interface whether consumed via Wails JS bindings or HTTP REST. Abstract this with a transport layer.

---

## 3. Tech Stack

| Layer | Technology | Justification |
|-------|-----------|---------------|
| **Backend** | Go 1.22+ | Native Wails support, excellent concurrency, single binary |
| **Frontend** | React 18 + Vite + TypeScript | Wails default, fast dev, type safety |
| **Styling** | TailwindCSS + shadcn/ui | Rapid UI, consistent design system |
| **State Mgmt** | Zustand | Lightweight, no boilerplate |
| **Backend Router** | Chi router | Lightweight, works with Wails and standalone HTTP |
| **Auth** | golang-jwt + bcrypt | Zero external dependencies |
| **DB** | SQLite (modernc/sqlite) | Pure Go driver, no CGO, works everywhere |
| **Job Queue** | Custom Go priority queue | Full control, no Redis needed for monolith |
| **Media** | FFmpeg | Industry standard, all video/audio/image ops |
| **Images** | ImageMagick | Convert, resize, compress, watermark |
| **Documents** | Pandoc + LibreOffice (headless) | DOCX↔PDF↔HTML etc. |
| **PDF Tools** | qpdf, pdftotext, pdfinfo | Merge, split, compress, extract text |
| **Archives** | Go standard `archive/*` | ZIP, TAR natively |

---

## 4. Project Structure

```
convertx/
├── backend/
│   ├── cmd/
│   │   ├── wails/             # Wails entry point (main.go)
│   │   └── server/            # Standalone HTTP server entry point
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handlers.go    # REST HTTP handlers
│   │   │   ├── wails.go       # Wails bridge bindings
│   │   │   └── middleware.go  # Auth, logging, CORS, recovery
│   │   ├── auth/
│   │   │   ├── jwt.go
│   │   │   └── password.go
│   │   ├── config/
│   │   │   └── config.go      # Viper-based config (.env, flags, defaults)
│   │   ├── converter/
│   │   │   ├── ffmpeg.go      # Video/audio operations
│   │   │   ├── imagemagick.go # Image operations
│   │   │   ├── documents.go   # LibreOffice/Pandoc operations
│   │   │   ├── pdf.go         # qpdf/pdftotext operations
│   │   │   └── pipeline.go    # Job orchestration & worker dispatch
│   │   ├── db/
│   │   │   ├── schema.sql     # SQLite schema
│   │   │   ├── queries.sql    # sqlc queries
│   │   │   └── db.go          # Connection & sqlc generated code
│   │   ├── models/
│   │   │   └── models.go      # Shared structs (Job, Tool, User, etc.)
│   │   ├── queue/
│   │   │   ├── queue.go       # Queue interface
│   │   │   ├── memory.go      # In-memory implementation (Wails)
│   │   │   └── persistent.go  # SQLite-backed implementation (Cloud)
│   │   ├── storage/
│   │   │   ├── storage.go     # Storage interface
│   │   │   ├── local.go       # OS temp dir implementation
│   │   │   └── disk.go        # Disk path implementation
│   │   ├── worker/
│   │   │   └── pool.go        # Goroutine worker pool
│   │   └── utils/
│   │       ├── validate.go    # MIME type, magic bytes, path sanitization
│   │       └── progress.go    # Progress parsing from FFmpeg/ImageMagick stdout
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── api/
│   │   │   └── client.ts      # Unified API client (auto-detects Wails vs HTTP)
│   │   ├── components/
│   │   │   ├── ui/            # shadcn/ui components (Button, Card, Input, etc.)
│   │   │   ├── FileDropzone.tsx
│   │   │   ├── ToolCard.tsx
│   │   │   ├── FormatSelector.tsx
│   │   │   ├── JobQueue.tsx
│   │   │   └── ProgressBar.tsx
│   │   ├── pages/
│   │   │   ├── Dashboard.tsx  # Tool picker grid
│   │   │   ├── Converter.tsx  # Main conversion interface
│   │   │   ├── Tools.tsx      # Additional tools (merge, split, etc.)
│   │   │   ├── Settings.tsx   # App settings
│   │   │   └── Auth.tsx       # Login/Register (cloud only)
│   │   ├── store/
│   │   │   ├── jobStore.ts    # Zustand: jobs, progress, history
│   │   │   ├── authStore.ts   # Zustand: JWT token, user
│   │   │   └── settingsStore.ts # Zustand: theme, defaults
│   │   ├── types/
│   │   │   └── index.ts       # Shared TypeScript interfaces
│   │   ├── hooks/
│   │   │   ├── useJobProgress.ts # SSE / Wails event listener
│   │   │   └── useApi.ts      # Unified API hook
│   │   └── App.tsx
│   ├── package.json
│   ├── vite.config.ts
│   └── tailwind.config.js
├── scripts/
│   ├── build-desktop.sh       # Build macOS .app bundle (Wails build)
│   └── build-docker.sh        # Build monolithic Docker image
├── Dockerfile                 # Multi-stage: FFmpeg base + Go + static frontend
├── docker-compose.yml         # For local cloud testing
├── wails.json                 # Wails configuration
├── Makefile                   # Common dev tasks
└── README.md                  # Dev setup + deployment guide
```

---

## 5. Core Design Decisions

### 5.1 Unified API Transport

**Problem**: Wails calls Go methods directly via JS bindings (`window.go.main.App.Convert`). Cloud mode needs HTTP REST. Maintain one implementation, wrap twice.

**Solution**: Define Go service interfaces first, then wrap with transport-specific adapters.

```go
// internal/converter/service.go
package converter

import "context"

type Service interface {
    Convert(ctx context.Context, req ConversionRequest) (*Job, error)
    Compress(ctx context.Context, req CompressionRequest) (*Job, error)
    Merge(ctx context.Context, req MergeRequest) (*Job, error)
    GetJobStatus(ctx context.Context, jobID string) (*JobStatus, error)
    ListTools(ctx context.Context) ([]ToolInfo, error)
    CancelJob(ctx context.Context, jobID string) error
}
```

Then implement:
- `internal/api/handlers.go` — HTTP wrappers (Chi router)
- `internal/api/wails.go` — Wails binding wrappers

Both call the same `converter.Service` methods.

### 5.2 Job Queue Strategy

Two implementations of one interface (`internal/queue/queue.go`):

```go
package queue

type Queue interface {
    Enqueue(job models.Job) error
    Dequeue() (models.Job, error)
    UpdateStatus(jobID string, status models.JobStatus) error
    GetStatus(jobID string) (models.JobStatus, error)
    ListActive() ([]models.Job, error)
}
```

| Mode | Implementation | Storage | Persist? |
|------|---------------|---------|----------|
| **Wails (Desktop)** | `MemoryQueue` | `sync.PriorityQueue` + `sync.Map` | No — acceptable for desktop |
| **Server (Docker)** | `PersistentQueue` | SQLite table `jobs` | Yes — survives restarts |

### 5.3 Worker Pool

```go
package worker

type Pool struct {
    workers   int           // Number of goroutines
    queue     queue.Queue   // Job queue
    service   converter.Service
    sem       chan struct{} // Semaphore to limit concurrency
}
```

- **Wails default**: 2 workers (don't overwhelm user's laptop)
- **Server default**: `runtime.NumCPU()` workers (use all cores on VPS)
- Configurable via `settingsStore` / env var

### 5.4 File Storage Strategy

```go
package storage

type Storage interface {
    SaveUpload(reader io.Reader, filename string) (storedPath string, err error)
    GetOutputPath(jobID string, extension string) string
    Delete(paths ...string) error
    Cleanup(maxAge time.Duration) error // Background cleanup of old files
}
```

| Mode | Implementation | Base Path |
|------|---------------|-----------|
| **Wails** | `LocalStorage` | `os.TempDir()/convertx/` |
| **Server** | `DiskStorage` | `/data/uploads/`, `/data/outputs/`, `/data/temp/` |

**Cleanup**: Background goroutine runs every 15 minutes, deletes files older than 24h.

### 5.5 Conversion Pipeline

Every operation follows the same flow:

```
1. UPLOAD      → Stream to Storage.SaveUpload() (don't buffer in memory)
2. VALIDATE    → Check size limits + MIME type + magic bytes
3. DETECT      → Determine input format (file extension not trusted alone)
4. QUEUE       → Enqueue job with priority + options
5. PROCESS     → Worker dequeues → runs appropriate tool (FFmpeg/ImageMagick/etc.)
6. PROGRESS    → Real-time updates (Wails events / SSE) parsed from tool stdout
7. COMPLETE    → Update status, store output path, trigger notification
8. DELIVER     → Wails: open in Finder / Cloud: HTTP download endpoint
```

---

## 6. Database Schema (SQLite)

```sql
-- schema.sql
-- Run with: sqlite3 convertx.db < schema.sql

-- Users (cloud mode only, NULLable user_id in jobs for Wails)
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Jobs (both modes)
CREATE TABLE jobs (
    id TEXT PRIMARY KEY,              -- UUID v4
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    status TEXT NOT NULL CHECK(status IN ('pending','processing','completed','failed','cancelled')),
    input_path TEXT NOT NULL,
    output_path TEXT,
    tool_type TEXT NOT NULL,          -- 'convert', 'compress', 'merge', 'split', 'extract'
    input_format TEXT NOT NULL,       -- 'mp4', 'jpg', 'pdf', etc.
    output_format TEXT,               -- nullable for tools like compress
    options TEXT,                     -- JSON: {"quality": 80, "resolution": "720p"}
    progress INTEGER DEFAULT 0 CHECK(progress >= 0 AND progress <= 100),
    error_message TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    started_at DATETIME,
    completed_at DATETIME
);

-- Indexes
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_user_id ON jobs(user_id);
CREATE INDEX idx_jobs_created_at ON jobs(created_at);

-- Sessions (cloud mode, optional but good practice for token revocation)
CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at DATETIME NOT NULL
);
```

**Use `sqlc`** to generate type-safe Go code from `queries.sql`. This eliminates manual SQL scanning and prevents runtime panics from type mismatches.

---

## 7. Frontend Architecture

### 7.1 Transport Detection (`src/api/client.ts`)

The React app must auto-detect whether it's running inside Wails or as a standalone SPA:

```typescript
// src/api/client.ts
const isWails = typeof window !== 'undefined' && !!(window as any).go;

export const api = {
  convert: async (req: ConversionRequest): Promise<Job> => {
    if (isWails) {
      return (window as any).go.main.App.Convert(req);
    }
    const res = await fetch('/api/convert', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(req),
    });
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  },

  // ... other methods follow same pattern
};
```

### 7.2 Real-Time Progress

- **Wails**: Use `EventsOn("job:progress")` and `EventsOn("job:complete")` from `runtime.Events...`
- **Cloud**: Use `EventSource('/api/jobs/:id/stream')` for Server-Sent Events

Wrap with a custom hook:

```typescript
// src/hooks/useJobProgress.ts
export function useJobProgress(jobId: string) {
  const [progress, setProgress] = useState(0);
  const [status, setStatus] = useState<JobStatus>('pending');

  useEffect(() => {
    if (isWails) {
      const unsubscribe = EventsOn('job:progress', (data: { jobId: string; progress: number }) => {
        if (data.jobId === jobId) setProgress(data.progress);
      });
      return unsubscribe;
    } else {
      const es = new EventSource(`/api/jobs/${jobId}/stream`);
      es.onmessage = (e) => {
        const data = JSON.parse(e.data);
        setProgress(data.progress);
        setStatus(data.status);
      };
      return () => es.close();
    }
  }, [jobId]);

  return { progress, status };
}
```

### 7.3 Key UI Components

| Component | Responsibility |
|-----------|---------------|
| `FileDropzone` | react-dropzone integration, validation, multiple files |
| `ToolCard` | Display available tools with icons and descriptions |
| `FormatSelector` | Searchable dropdown showing supported input/output pairs |
| `JobQueue` | Slide-out drawer with active/pending/completed jobs |
| `ProgressBar` | Animated progress with estimated time |
| `AuthModal` | Login/register form (only rendered in cloud mode) |

### 7.4 UI/UX Requirements

- **Drag & drop** anywhere on dashboard to initiate upload
- **Context-aware format selector**: only show formats valid for the detected input MIME type
- **Batch processing**: queue multiple files, process sequentially or in parallel (configurable)
- **Quick actions**: "Compress for Email", "Web Optimized", "1080p MP4" presets
- **macOS native feel**: vibrancy, rounded corners, appropriate padding

---

## 8. Authentication (Cloud Mode Only)

### 8.1 JWT-Based Auth

```
POST /api/auth/register
  Body: { email, password }
  Response: { token, user }

POST /api/auth/login
  Body: { email, password }
  Response: { token, user }

GET /api/auth/me
  Headers: Authorization: Bearer <token>
  Response: { id, email, created_at }
```

### 8.2 Middleware Stack (Server Mode)

```go
// middleware.go — applied in order:
func MiddlewareStack() []func(http.Handler) http.Handler {
    return []func(http.Handler) http.Handler{
        Recovery,           // Panic recovery
        Logger,             // Request logging
        CORS,               // Allow frontend origin
        RateLimit(10),      // 10 req/min per IP (auth endpoints exempt)
        AuthOptional,       // Populate context with user if token present
    }
}
```

**Wails mode**: No auth middleware. `AuthOptional` always returns nil user.

---

## 9. Docker Monolith Configuration

### 9.1 Dockerfile (Multi-Stage)

```dockerfile
# =============================================================================
# Stage 1: Build Frontend
# =============================================================================
FROM node:20-alpine AS frontend-builder
WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# =============================================================================
# Stage 2: Build Go Backend
# =============================================================================
FROM golang:1.22-alpine AS backend-builder
RUN apk add --no-cache git
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# CGO_ENABLED=0 for standalone binary (no C dependencies)
RUN CGO_ENABLED=0 go build -ldflags='-w -s' -o /convertx-server ./cmd/server

# =============================================================================
# Stage 3: Runtime Image
# =============================================================================
# jrottenberg/ffmpeg provides FFmpeg + common codecs pre-built
FROM jrottenberg/ffmpeg:6.1-alpine

# Install additional conversion tools
RUN apk add --no-cache \
    imagemagick \
    libreoffice \
    qpdf \
    poppler-utils \
    ca-certificates

# Non-root user for security
RUN adduser -D -u 1000 convertx

# Copy built artifacts
COPY --from=frontend-builder /app/dist /static
COPY --from=backend-builder /convertx-server /usr/local/bin/

# Create data directory
RUN mkdir -p /data && chown -R convertx:convertx /data

ENV STATIC_DIR=/static
ENV DATA_DIR=/data
ENV PORT=8080

VOLUME ["/data"]
EXPOSE 8080

USER convertx
ENTRYPOINT ["convertx-server"]
```

### 9.2 Key Characteristics

| Aspect | Decision |
|--------|----------|
| **Base Image** | `jrottenberg/ffmpeg:6.1-alpine` — FFmpeg pre-installed |
| **Non-root** | `USER convertx` for principle of least privilege |
| **Volume** | `/data` for SQLite + uploads + outputs (survives container restarts) |
| **Size** | ~300-400MB (unavoidable with FFmpeg + LibreOffice) |
| **Port** | Configurable via `PORT` env var, defaults to 8080 |

### 9.3 docker-compose.yml (Local Testing)

```yaml
version: '3.8'
services:
  convertx:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./data:/data
    environment:
      - MODE=server
      - JWT_SECRET=change-me-in-production
      - MAX_FILE_SIZE=500MB
      - WORKER_COUNT=4
    restart: unless-stopped
```

---

## 10. Development Phases

### Phase 1: Foundation (Weeks 1–2)

**Goal**: `wails dev` opens a working app with file upload and fake conversion.

- [ ] Initialize Wails project: `wails init -n convertx -t react-ts`
- [ ] Set up directory structure (`backend/internal/*`, `frontend/src/*`)
- [ ] Configure Chi router in `cmd/server` (even if empty handlers)
- [ ] Set up `modernc.org/sqlite` + `sqlc`:
  - Write `schema.sql`
  - Write basic queries (`CreateJob`, `GetJob`, `UpdateJobStatus`)
  - Run `sqlc generate`
- [ ] Implement `models` package
- [ ] Implement `storage.LocalStorage` (temp dir based)
- [ ] Implement `queue.MemoryQueue` (in-memory with sync)
- [ ] Build `FileDropzone` component
- [ ] Wire up Wails bridge: `App.UploadFile()` → save to temp → return job ID
- [ ] Display job in `JobQueue` component

**Deliverable**: Drag file into app → see it appear in queue with "pending" status.

---

### Phase 2: Core Conversion Engine (Weeks 3–5)

**Goal**: Real conversions work for images, video, audio.

- [ ] **FFmpeg integration** (`converter/ffmpeg.go`):
  - Build command generator for common conversions
  - Parse `-progress` stdout for real-time updates
  - Handle errors gracefully (inspect stderr)
- [ ] **ImageMagick integration** (`converter/imagemagick.go`):
  - Convert between formats (JPG ↔ PNG ↔ WEBP ↔ AVIF)
  - Resize, compress, crop, rotate
  - Parse `convert` output or use `-monitor`
- [ ] **Document conversion** (`converter/documents.go`):
  - LibreOffice headless: `soffice --headless --convert-to pdf ...`
  - Pandoc for markdown/html ↔ docx
- [ ] **PDF tools** (`converter/pdf.go`):
  - `qpdf` for merge, split, compress
  - `pdftotext` for text extraction
- [ ] **Archive tools** (`converter/archives.go`):
  - Go native: ZIP creation/extraction
- [ ] **Pipeline orchestration**:
  - Worker pool dequeues jobs
  - Routes to correct converter based on `tool_type` + `input_format`
  - Updates job status and progress in real-time
  - Handles tool binary absence gracefully (return 500 with clear message)
- [ ] **Progress reporting**:
  - Wails: `runtime.EventsEmit` progress updates
  - Verify frontend `useJobProgress` hook receives and displays them

**Deliverable**: Can convert a video to GIF, compress a JPG, convert DOCX to PDF — all showing live progress.

---

### Phase 3: Desktop Polish (Weeks 6–7)

**Goal**: Feels like a real macOS app.

- [ ] macOS app bundle configuration:
  - `wails build -platform darwin/universal`
  - Custom `Info.plist` (app name, bundle ID: `com.convertx.app`)
  - App icon (provide 1024x1024 PNG, Wails generates set)
- [ ] Native file dialogs:
  - `runtime.OpenFileDialog` for file picker
  - `runtime.SaveFileDialog` for "Save As..."
- [ ] Native notifications:
  - `runtime.NotificationSend` when job completes
- [ ] Menu bar / tray (optional but nice):
  - `runtime.TraySetTrayIcon` for quick access
- [ ] Settings page:
  - Default output directory
  - Max concurrent jobs
  - Theme (light/dark/system)
  - Post-conversion action (open in Finder, open file, nothing)
- [ ] Auto-updater:
  - Integrate Sparkle framework (macOS standard)
  - Or use Wails built-in auto-update if available

**Deliverable**: Signed `.app` bundle that can be distributed. Double-click → drag file → get notification → open result in Preview.

---

### Phase 4: Cloud Self-Hosting (Weeks 8–9)

**Goal**: `docker run` gives a working web app accessible from browser.

- [ ] Implement `cmd/server/main.go`:
  - Chi router with all REST handlers
  - Serve static frontend from `/static` (embedded or filesystem)
  - SPA fallback: `/*` → `index.html`
- [ ] Implement `queue.PersistentQueue`:
  - All queue operations backed by SQLite `jobs` table
  - Survives server restarts
- [ ] Implement `storage.DiskStorage`:
  - Base path `/data/...`
  - Same interface as `LocalStorage`
- [ ] Authentication system:
  - `auth/password.go`: bcrypt hashing
  - `auth/jwt.go`: HS256 token generation/validation
  - Register/login handlers
  - Protected routes middleware
- [ ] Progress streaming endpoint:
  - `GET /api/jobs/:id/stream` — Server-Sent Events
  - Poll DB or use in-memory tracker for updates
- [ ] Dockerfile (multi-stage as specified)
- [ ] `docker-compose.yml` for local testing
- [ ] Environment-based configuration:
  - `MODE=server` activates auth, HTTP server, persistent queue
  - `JWT_SECRET`, `PORT`, `MAX_FILE_SIZE`, `WORKER_COUNT`
- [ ] Build scripts:
  - `scripts/build-desktop.sh` — builds macOS `.app`
  - `scripts/build-docker.sh` — builds and tags Docker image
- [ ] README section:
  - Deploy to AWS EC2 (user-data script)
  - Deploy to DigitalOcean Droplet
  - Deploy to Render / Railway (less ideal for heavy processing)

**Deliverable**: `docker run -p 8080:8080 convertx` → open browser → register → upload → convert → download.

---

### Phase 5: Advanced Tools & Polish (Weeks 10–12)

**Goal**: Feature parity with common FreeConvert workflows.

- [ ] **Batch processing**:
  - Upload multiple files
  - Apply same operation to all
  - ZIP download of all outputs
- [ ] **Additional tools**:
  - Merge PDFs (multi-file upload)
  - Split PDF (page range input)
  - OCR with Tesseract (image → searchable PDF)
  - Watermark (text/image overlay on PDF/video)
  - Trim video/audio (time range)
  - Extract audio from video
  - Convert to GIF (video segment)
- [ ] **Presets**:
  - "Email Friendly": compress image to 800px wide, 80% quality
  - "Social Media": video to 1080p MP4, 30fps
  - "Web Optimized": image to WEBP, video to H.264 MP4
  - "Print Quality": PDF with embedded fonts, image to 300 DPI
- [ ] **Error handling**:
  - Tool not installed → clear error message telling user to install it
  - Invalid file → reject before queueing
  - Timeout → configurable per-tool timeout (default 5 min)
  - Retry once for transient failures
- [ ] **Testing**:
  - Unit tests for `converter` package (mock tool execution)
  - Unit tests for `queue` package
  - Integration test: upload → convert → download (using test fixtures)
- [ ] **CI/CD** (GitHub Actions):
  - `.github/workflows/build.yml`:
    - Build frontend
    - Test Go backend
    - Build Docker image, push to GHCR
    - Build macOS .app, attach to release
- [ ] **Documentation**:
  - `CONTRIBUTING.md` — dev setup, running locally, adding converters
  - `DEPLOY.md` — step-by-step for EC2, DO, etc.
  - `API.md` — REST API reference (auto-generated from handlers)

**Deliverable**: v1.0 release with GitHub release assets (`.dmg` + Docker image).

---

## 11. Security Checklist

Implement these before any public release:

- [ ] **File validation**: Check MIME type via `http.DetectContentType` + magic bytes (first 512 bytes)
- [ ] **Path traversal**: Never use user-provided filenames directly. Generate UUIDs for internal storage.
- [ ] **Size limits**: Reject uploads > configurable limit (default 500MB desktop, 2GB cloud)
- [ ] **Timeout**: Every subprocess (FFmpeg, ImageMagick) gets a context timeout
- [ ] **Resource limits**: Consider running tools with `ulimit` or cgroups in Docker
- [ ] **Rate limiting**: Cloud mode — 10 req/min per IP on auth, 100 req/min on API
- [ ] **CORS**: Only allow same-origin in cloud mode (or configurable allowed origins)
- [ ] **Input sanitization**: Escape shell arguments strictly (use `exec.Command` with slice args, never string concatenation)

---

## 12. Performance Considerations

| Concern | Strategy |
|---------|----------|
| **Large uploads** | Stream directly to disk. Never `ioutil.ReadAll`. |
| **Video conversion** | FFmpeg `-progress pipe:1` for real-time progress. Use `-y` to overwrite. |
| **Concurrent jobs** | Worker pool with semaphore. Default 2 for desktop (don't freeze UI), NCPU for server. |
| **Memory** | Process one file per worker. Use temp files, not buffers. |
| **Disk I/O** | Use fast temp filesystem in Docker (`/tmp` tmpfs if possible). |
| **Cloud scale** | Stateless by design. SQLite on volume is single-node. For multi-node, extract queue to Redis later. |

---

## 13. Open Source & Distribution

| Aspect | Decision |
|--------|----------|
| **License** | MIT (permissive) or AGPL (forces cloud hosts to open-source). Recommend AGPL if you want to prevent proprietary hosting without contribution. |
| **Monetization** | None in OSS. Offer managed cloud hosting as a SaaS later (separate repo). |
| **Contributing** | Clear `CONTRIBUTING.md` with dev setup, code style (`gofmt`, `eslint`), PR template. |
| **Releases** | GitHub Actions builds: macOS `.dmg`, Linux binary, Docker image `ghcr.io/yourname/convertx`. |
| **Badges** | Build passing, Go report card, Docker pulls, latest release. |

---

## 14. Common Pitfalls to Avoid

1. **Don't buffer files in memory**: Always stream to disk. A 2GB video will OOM your server.
2. **Don't trust file extensions**: Validate MIME types and magic numbers.
3. **Don't forget tool binary checks**: At startup, verify `ffmpeg`, `convert`, `soffice` exist. Log clear warnings if missing.
4. **Don't block the Wails UI**: Run conversions in goroutines, use `runtime.EventsEmit` to communicate back.
5. **Don't hardcode paths**: Use `os.TempDir()`, `os.UserHomeDir()`, or configurable paths.
6. **Don't skip error handling in workers**: A panic in one worker shouldn't crash the whole app. Use `recover()`.
7. **Don't forget cleanup**: Old temp files fill up disks. Background cleanup goroutine is essential.

---

## 15. Next Steps

To begin implementation, start with **Phase 1**:

```bash
# 1. Install prerequisites
brew install wails
brew install ffmpeg
brew install imagemagick
brew install libreoffice
brew install qpdf
brew install poppler

# 2. Initialize project
wails init -n convertx -t react-ts -d .

# 3. Create directory structure
mkdir -p backend/internal/{api,auth,config,converter,db,models,queue,storage,worker,utils}
mkdir -p frontend/src/{api,components,pages,store,types,hooks}

# 4. Initialize Go module
cd backend
go mod init github.com/yourusername/convertx/backend

# 5. Install dependencies
go get github.com/go-chi/chi/v5
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
go get modernc.org/sqlite
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# 6. Start building Phase 1!
```

---

**Good luck building ConvertX!** Remember: start small, get the file upload → queue → status flow working first. Add converters one by one. Test each phase before moving on.
