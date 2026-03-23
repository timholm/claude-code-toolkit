# Quick Start

## Setup

```bash
cd web-new
npm install
```

This installs all dependencies (React, Tailwind, TanStack Query, Zustand, etc.).

## Development

```bash
npm run dev
```

Starts the dev server at **http://localhost:5173**

The dev server proxies:
- `/api/*` → `http://localhost:8080`
- `/ws` → `ws://localhost:8080`

So if you have the Go backend running on `:8080`, the frontend will automatically connect.

## Production Build

```bash
npm run build
```

Output goes to `../dist/dashboard/` and contains:
- `index.html` — Main page
- `assets/` — JS bundles
- `assets/` — CSS files

The Go backend embeds all of this at build time via `go:embed`.

## Testing Locally

### Terminal 1: Backend

```bash
cd /Users/tim/workcenter
go run ./cmd/dashboard -addr :8080 -claude-dir ~/.claude/
```

(Or use `make build-local && ./dist/dashboard ...`)

### Terminal 2: Frontend

```bash
cd /Users/tim/workcenter/web-new
npm run dev
```

Open **http://localhost:5173** in your browser.

You should see:
- ✅ Connection status (should show "Connected")
- ✅ Team list in sidebar (if teams exist)
- ✅ Real-time updates via WebSocket

## Useful Commands

```bash
# Check TypeScript for errors (without emitting)
npm run type-check

# Preview production build locally
npm run build && npm run preview
```

## Structure Overview

- `src/App.tsx` — Main component, sets up event stream
- `src/components/` — UI components (Header, Sidebar, TeamView, etc.)
- `src/hooks/` — Custom hooks (useTeams, useEvents)
- `src/lib/api.ts` — API client for backend
- `src/store/app.ts` — Zustand stores for UI + data state
- `src/index.css` — Tailwind styles + component definitions

## Design System

All styling via Tailwind classes. Key custom components:

- `.card` — Elevated container
- `.status-badge` — Status indicator (active, idle, working, blocked)
- `.btn`, `.btn-primary`, `.btn-danger` — Buttons
- `.input` — Form fields

See `src/index.css` for all custom component classes.

## Tips

- **Dark mode only** — Currently configured for dark theme only. Light mode can be added by updating Tailwind config.
- **Responsive** — Sidebar collapses on smaller screens. Check breakpoints in `tailwind.config.ts`.
- **Real-time** — All updates come via WebSocket. No polling.
- **Type safety** — All TypeScript, no `any` types.

## Debugging

Open browser DevTools (F12):
- **Console** — Check for API errors, WebSocket messages
- **Network** → WS → `/ws` — See real-time events flowing in
- **React DevTools** — Inspect component state, props

## Deployment

Build and embed in Go binary:

```bash
cd web-new
npm run build

cd ..
make build  # Recompiles Go with embedded frontend
```

Then deploy the binary to Kubernetes. It serves the dashboard at `/`.

---

Happy building! Questions? Check `/web-new/README.md` for architecture details.
