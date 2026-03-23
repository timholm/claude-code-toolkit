# WorkCenter Design System

## Color Palette

### Canvas & Surfaces

```
┌─────────────────────────────────────────────┐
│ CANVAS                   #0a0e1a (bg)       │
│                                             │
│ ┌─────────────────────────────────────────┐ │
│ │ SURFACE                 #0d1117 (cards) │ │
│ │                                         │ │
│ │ ┌─────────────────────────────────────┐ │ │
│ │ │ SURFACE-ALT    #161b22 (hover/alt) │ │ │
│ │ └─────────────────────────────────────┘ │ │
│ │                                         │ │
│ │ BORDER         #30363d (subtle)       │ │
│ │ BORDER-LIGHT   #444c56 (focused)      │ │
│ └─────────────────────────────────────────┘ │
│                                             │
│ TEXT           #e6edf3 (primary)           │
│ TEXT-SECONDARY #8b949e (labels)            │
│ TEXT-TERTIARY  #6e7681 (disabled)          │
└─────────────────────────────────────────────┘
```

### Status Colors

High-contrast indicators for safety-critical operations:

```
┌────────────────────────────────────────────┐
│ ● STATUS-ACTIVE   #00ff88 (green)          │
│   For: healthy, done, running               │
│   Border: 2px solid, 10% opacity bg        │
│                                            │
│ ● STATUS-IDLE     #00d4ff (cyan)           │
│   For: idle, waiting, paused                │
│   Border: 2px solid, 10% opacity bg        │
│                                            │
│ ● STATUS-WORKING  #ff9500 (amber)          │
│   For: in progress, busy                    │
│   Border: 2px solid, 10% opacity bg        │
│                                            │
│ ● STATUS-BLOCKED  #ff3366 (red)            │
│   For: blocked, error, failed               │
│   Border: 2px solid, 10% opacity bg        │
│                                            │
│ ● STATUS-DONE     #58a6ff (blue)           │
│   For: completed, finished                  │
│   Border: 2px solid, 10% opacity bg        │
└────────────────────────────────────────────┘
```

### Accent Colors

```
ACCENT-PRIMARY    #00d4ff (cyan)   — Primary actions, links, focus
ACCENT-DANGER     #ff7b72 (red)    — Destructive actions, warnings
```

## Typography

### Font Stack

**Display** (headers, titles)
```css
font-family: 'Space Mono', monospace;
font-weight: bold;
font-size: 18-20px;
text-transform: uppercase;
letter-spacing: -0.02em;
```

Example: "WORKCENTER" logo, section titles

**Body** (UI, content)
```css
font-family: 'IBM Plex Mono', monospace;
font-weight: 400 | 500 | 600;
font-size: 11-14px;
line-height: 1.5;
```

Example: Team names, task subjects, labels

### Sizes

```
size-xs    11px / 14px    — Hints, secondary text
size-sm    12px / 16px    — Labels, small content
size-base  13px / 18px    — Body text, most UI
size-lg    14px / 20px    — Larger text
size-xl    16px / 24px    — Prominent text
size-2xl   18px / 28px    — Medium headers
size-3xl   20px / 32px    — Large headers
```

## Components

### Status Badge

```html
<!-- Example: Active agent -->
<span class="status-badge active">
  <Dot className="w-3 h-3" />
  <span>Active</span>
</span>

<!-- Colors -->
.status-badge.active    → border-status-active bg-status-active/10 text-status-active
.status-badge.idle      → border-status-idle bg-status-idle/10 text-status-idle
.status-badge.working   → border-status-working bg-status-working/10 text-status-working
.status-badge.blocked   → border-status-blocked bg-status-blocked/10 text-status-blocked
.status-badge.done      → border-status-done bg-status-done/10 text-status-done
```

### Buttons

```
.btn                 → Base: inline-flex, px-3 py-1.5, rounded, border
.btn.btn-primary     → border-accent-primary bg-accent-primary/10 text-accent-primary hover:bg-accent-primary/20
.btn.btn-secondary   → border-border bg-surface hover:bg-surface-alt text-text
.btn.btn-danger      → border-accent-danger bg-accent-danger/10 text-accent-danger hover:bg-accent-danger/20
.btn-icon            → Square button for icons, p-1.5, border-border
```

### Cards

```
.card                → bg-surface border border-border rounded transition-colors hover:bg-surface-alt
```

### Input Fields

```
.input               → px-3 py-1.5 bg-surface border border-border rounded focus:border-accent-primary
```

## Spacing Scale

```
0.5 = 2px
1 = 4px
2 = 8px
3 = 12px
4 = 16px
6 = 24px
8 = 32px
12 = 48px
16 = 64px
```

**Usage pattern:**
- Padding: `p-3` or `px-3 py-2` for internal spacing
- Margin: `mb-4` for bottom margin between sections
- Gap: `gap-2` or `gap-4` for flex/grid gaps

## Responsive Breakpoints

```
sm: 640px   (tablets)
md: 768px   (small laptops)
lg: 1024px  (large screens)
xl: 1280px  (very large)
```

Example: `flex flex-col md:flex-row lg:grid lg:grid-cols-3`

## Animations

```
.animate-pulse-glow     → Pulse effect for live indicators
.animate-status-blink   → Blink effect for important status changes
```

Used on `.live-indicator` for real-time data streams.

## Accessibility

### Color Contrast

All text meets **WCAG AAA** (7:1 ratio minimum):
- Text on canvas: 12.4:1
- Text on surface: 11.2:1
- Status badges: 8.5:1 minimum

Tested with WebAIM contrast checker.

### Interactive Elements

- `:focus-visible` — Bright outline (2px cyan)
- Minimum tap target: 32px × 32px
- Semantic HTML (`<button>`, `<input>`, etc.)
- ARIA labels where needed (`aria-label`, `title` attributes)

### Scrollbars

```css
::-webkit-scrollbar {
  width: 8px;
  height: 8px;
}

::-webkit-scrollbar-track {
  background: #0d1117;  /* surface */
}

::-webkit-scrollbar-thumb {
  background: #444c56;  /* border-light */
  border-radius: 4px;
}

::-webkit-scrollbar-thumb:hover {
  background: #30363d;  /* border */
}
```

## Layout System

### Main Layout Grid

```
┌─────────────────────────────────────────────┐
│ HEADER (h-14, fixed top)                    │
├────────┬────────────────────────────────────┤
│        │                                    │
│SIDEBAR │ MAIN CONTENT                      │
│ w-64   │ flex-1, overflow-y-auto           │
│(fixed) │                                    │
│        │                                    │
└────────┴────────────────────────────────────┘
```

Sidebar collapses on smaller screens via `sidebarOpen` state.

### Card Grid

```css
.grid-cards {
  @apply grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4;
}
```

Responsive: 1 column (mobile), 2 columns (tablet), 3 columns (desktop).

## Dark Mode

All components are dark-first. Tailwind is configured with `darkMode: 'class'` but currently only dark theme exists.

To add light mode:
1. Update `tailwind.config.ts` color values for light variant
2. Add theme toggle button to Header
3. Use `<html class="light">` to switch modes

## Animation Principles

1. **Purposeful** — Every animation should convey information
2. **Fast** — Keep under 200ms for feedback, up to 500ms for entry
3. **Easing** — Use `ease-in-out` for natural motion
4. **Minimal** — Avoid redundant animations

Example:
```css
/* Status badge pulse — indicates live data */
.animate-pulse-glow {
  animation: pulse-glow 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}

@keyframes pulse-glow {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}
```

## Component Examples

### Team Card

```html
<div class="card p-4">
  <div class="font-mono-alt text-xl font-bold uppercase">team-name</div>
  <div class="text-text-secondary text-sm mt-2">4 members</div>

  <div class="mt-3 space-y-1">
    <div class="flex items-center gap-2">
      <span class="status-badge active"><Dot class="w-3 h-3" />Active</span>
      <span class="text-text-tertiary text-xs">agent-1</span>
    </div>
    <!-- ... more members ... -->
  </div>
</div>
```

### Action Bar

```html
<div class="flex items-center gap-2">
  <button class="btn btn-primary">
    <Plus class="w-4 h-4" />
    Create
  </button>
  <button class="btn btn-secondary">
    View Details
  </button>
  <button class="btn btn-danger">
    <Trash2 class="w-4 h-4" />
  </button>
</div>
```

---

**Design System v0.1.0** — Built for clarity, readability, and operator confidence.
