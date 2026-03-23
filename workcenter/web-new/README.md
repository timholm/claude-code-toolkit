# WorkCenter Dashboard (New Frontend)

Modern React-based dashboard for WorkCenter — the operations layer for Claude Code agent teams.

## Architecture

- **Framework**: React 19 + TypeScript
- **Styling**: Tailwind CSS v4 + dark mode
- **State**: Zustand (client state) + TanStack Query (server state)
- **Visualization**: Recharts (for real-time metrics)
- **Icons**: Lucide React
- **Build**: Vite

## Aesthetic

**Industrial brutalist dashboard** designed for platform engineers:
- High-contrast dark theme (WCAG AAA compliant)
- Monospace typography (IBM Plex Mono + Space Mono)
- Data-forward layout — shows actual state without abstraction
- Mechanical precision — command-line aesthetics but visual
- Real-time focus — live WebSocket integration

## Project Structure

```
src/
  App.tsx                 - Main app component
  main.tsx               - React entry point
  index.css              - Tailwind + global styles

  components/
    Header.tsx           - Top navigation bar
    Sidebar.tsx          - Team list sidebar
    TeamView.tsx         - Team details + task board
    SpawnModal.tsx       - Dialog for spawning agents
    StatusBadge.tsx      - Status indicator component

  hooks/
    useTeams.ts          - React Query hooks for team data
    useEvents.ts         - WebSocket event stream hook

  lib/
    api.ts               - WorkCenter API client
    utils.ts             - Utility functions (formatting, classnames)

  store/
    app.ts               - Zustand state stores (UI + data)
```

## Development

```bash
# Install dependencies
npm install

# Start dev server (with backend proxy)
npm run dev

# Build for production
npm run build

# Type check
npm run type-check
```

Dev server runs on `http://localhost:5173` with API proxy to `http://localhost:8080`.

## Building for Deployment

The Go backend embeds the built dashboard HTML/JS/CSS via `go:embed`. To update:

```bash
cd web-new
npm run build
# Output goes to ../dist/dashboard/
```

Then rebuild the Go binary:

```bash
cd ..
make build  # Cross-compile for arm64
```

## API Integration

The dashboard communicates with the WorkCenter backend via:

- **REST API** (`/api/v1/*`) — for data fetching and mutations
- **WebSocket** (`/ws`) — for real-time event stream

Events are flattened by the backend (Data fields merged into top level) for easier consumption.

## Design System

### Colors

- **Canvas**: `#0a0e1a` (background)
- **Surface**: `#0d1117` (cards, panels)
- **Status Active**: `#00ff88` (green, healthy/done)
- **Status Idle**: `#00d4ff` (cyan, idle)
- **Status Working**: `#ff9500` (amber, in progress)
- **Status Blocked**: `#ff3366` (red, blocked/error)

### Typography

- **Display**: Space Mono (bold, all-caps headers)
- **Body**: IBM Plex Mono (UI, data)

### Components

- `.card` — elevated container with hover effect
- `.status-badge` — status indicator with color/icon
- `.btn`, `.btn-primary`, `.btn-danger` — action buttons
- `.input` — form field
- `.live-indicator` — pulsing dot for active streams

See `src/index.css` for all defined component classes.

## Performance

- **Code splitting**: Vite automatically splits chunks
- **Lazy loading**: Routes and modals are dynamically imported
- **Real-time updates**: WebSocket instead of polling
- **Stale-while-revalidate**: React Query with smart cache invalidation

## Deployment

Built dashboard is embedded in the Go binary at `dist/dashboard/`. Access via:

```
http://<workcenter-host>:8080/
```

No separate static file serving required — the Go `http.FileServer` serves the embedded files.

## Contributing

Follow the project code style:
- Use TypeScript for type safety
- Keep components focused and small
- Use Zustand for client state, React Query for server state
- Prefer composition over props drilling
- All CSS via Tailwind classes — no separate `.module.css` files
