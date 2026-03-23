# Brain Interface Architecture

Version: 0.1.0
Date: 2026-03-06

Single-file living brain visualization for the WorkCenter dashboard. All JavaScript is inline in `web/index.html`. No build step. External dependencies loaded from CDN: D3 v7, Google Fonts (IBM Plex Mono).

---

## 1. File Structure

`web/index.html` contains everything:

```
<!DOCTYPE html>
<html>
<head>
  <link href="fonts.googleapis.com/.../IBM+Plex+Mono" rel="stylesheet">
  <script src="d3js.org/d3.v7.min.js"></script>
  <style>/* all CSS inline */</style>
</head>
<body>
  <canvas id="brain"></canvas>
  <!-- HTML overlay elements for UI -->
  <div id="hud">...</div>
  <div id="input-bar">...</div>
  <div id="tooltip">...</div>
  <div id="drawer">...</div>
  <div id="activity-feed">...</div>
  <script>
    // Module 1: Shared State
    // Module 2: BrainData
    // Module 3: BrainSimulation
    // Module 4: BrainRenderer
    // Module 5: BrainUI
    // Module 6: BrainAPI
    // Boot sequence
  </script>
</body>
</html>
```

Modules are declared as plain objects or closures in a single `<script>` block. No ES modules, no imports. Order matters: State first, then Data, Simulation, Renderer, UI, API.

---

## 2. Shared State

Central mutable state object. Every module reads and writes this directly. No event emitter, no proxy, no reactivity layer. Modules coordinate through the animation loop.

```javascript
const state = {
  // --- Graph data ---
  nodes: [],
  // Each node: {
  //   id: string,           // unique identifier (task ID or "team:{name}")
  //   label: string,        // display name
  //   description: string,  // full description (shown in drawer)
  //   status: string,       // "objective" | "active" | "completed" | "blocked" | "pending"
  //   agent: string|null,   // owning agent name, or null
  //   agentColor: string|null, // color from team config
  //   x: number, y: number, // position (managed by D3)
  //   vx: number, vy: number, // velocity (managed by D3)
  //   fx: number|null, fy: number|null, // fixed position (for pinning)
  //   root: boolean,        // true for objective/team root nodes
  //   radius: number,       // base radius in pixels (10-30 depending on type)
  //   pulsePhase: number,   // animation phase offset (random 0-2PI)
  //   fireUntil: number,    // timestamp: show firing animation until this time
  //   spawnedAt: number,    // timestamp: when this node was added (for nucleation)
  //   blockedBy: string[],  // IDs of blocking tasks
  //   blocks: string[],     // IDs of tasks this blocks
  // }

  edges: [],
  // Each edge: {
  //   source: string,       // node ID (D3 resolves to object reference)
  //   target: string,       // node ID
  //   strength: number,     // 0.0-1.0, affects link force and visual opacity
  //   particles: [],        // active particles traveling along this edge
  //   // Each particle: { t: number (0-1 progress), speed: number, color: string }
  // }

  agents: [],
  // Each agent: {
  //   id: string,           // agent name
  //   color: string,        // assigned color from team config
  //   status: string,       // "idle" | "working" | "waiting" | "done"
  //   currentNodeId: string|null, // node this agent is working on
  // }

  // --- D3 references ---
  simulation: null,          // d3.forceSimulation instance
  canvas: null,              // HTMLCanvasElement
  ctx: null,                 // CanvasRenderingContext2D
  transform: null,           // d3.zoomIdentity (set after D3 loads)

  // --- Connection ---
  ws: null,                  // WebSocket instance
  wsConnected: false,
  wsReconnectDelay: 1000,    // current reconnect delay (exponential backoff)

  // --- Interaction ---
  selectedNode: null,        // node object or null
  hoveredNode: null,         // node object or null
  mouseX: 0,                 // canvas-space mouse position
  mouseY: 0,
  draggingNode: null,        // node being dragged, or null

  // --- UI state ---
  drawerOpen: false,
  inputFocused: false,
  activityLog: [],           // [{text, timestamp, color, opacity}], max 50 entries

  // --- Timing ---
  now: 0,                    // current timestamp (updated each frame)
  deltaTime: 0,              // ms since last frame
  lastFrameTime: 0,

  // --- Config ---
  demoMode: false,           // true if no backend detected
};
```

---

## 3. BrainSimulation

Owns the D3 force simulation. Responsible for node positioning, clustering, and physics.

### 3.1 Init

```javascript
const BrainSimulation = {
  init(state) { ... },
  addNode(state, node) { ... },
  removeNode(state, nodeId) { ... },
  addEdge(state, edge) { ... },
  removeEdge(state, sourceId, targetId) { ... },
  reheat(state) { ... },
};
```

`init(state)` creates the simulation:

```javascript
function init(state) {
  state.simulation = d3.forceSimulation(state.nodes)
    .force('charge', d3.forceManyBody()
      .strength(d => d.root ? -400 : -150)
      .distanceMin(20)
      .distanceMax(500)
    )
    .force('link', d3.forceLink(state.edges)
      .id(d => d.id)
      .distance(d => d.strength > 0.7 ? 80 : 140)
      .strength(d => d.strength * 0.8)
    )
    .force('center', d3.forceCenter(
      state.canvas.width / 2,
      state.canvas.height / 2
    ).strength(0.03))
    .force('collision', d3.forceCollide()
      .radius(d => d.radius + 8)
      .strength(0.7)
      .iterations(2)
    )
    .force('cluster', clusterForce(0.15))
    .velocityDecay(0.35)
    .alphaDecay(0.008)
    .alphaMin(0.005)
    .on('tick', null); // we drive ticks manually in the render loop

  state.simulation.stop(); // manual stepping only
}
```

### 3.2 Force Parameters

| Force | Parameter | Value | Purpose |
|---|---|---|---|
| charge | strength (root) | -400 | Root nodes push harder, create space |
| charge | strength (leaf) | -150 | Leaf nodes settle closer together |
| charge | distanceMin | 20 | Prevents overlap jitter |
| charge | distanceMax | 500 | Limits long-range repulsion for perf |
| link | distance (strong) | 80 | Tightly coupled tasks stay close |
| link | distance (weak) | 140 | Loosely coupled tasks drift apart |
| link | strength | edge.strength * 0.8 | Scaled by edge weight |
| center | strength | 0.03 | Very gentle centering (organic drift) |
| collision | radius | node.radius + 8 | Padding around each node |
| collision | strength | 0.7 | Firm but not rigid |
| collision | iterations | 2 | Balance quality vs. performance |
| cluster | strength | 0.15 | Custom force: siblings attract |
| -- | velocityDecay | 0.35 | Medium damping (0 = frictionless, 1 = frozen) |
| -- | alphaDecay | 0.008 | Slow cooling (simulation stays alive longer) |
| -- | alphaMin | 0.005 | Simulation never fully stops (ambient drift) |

### 3.3 Custom Cluster Force

Nodes sharing a parent (connected to the same root/objective node) are gently attracted to each other's centroid. This creates organic grouping without explicit clustering.

```javascript
function clusterForce(strength) {
  let nodes;
  function force(alpha) {
    // Build clusters: group nodes by their root ancestor
    const clusters = new Map(); // rootId -> [node, ...]
    for (const node of nodes) {
      const rootId = findRoot(node, state.edges, state.nodes);
      if (!clusters.has(rootId)) clusters.set(rootId, []);
      clusters.get(rootId).push(node);
    }
    // For each cluster, compute centroid and apply gentle attraction
    for (const [, members] of clusters) {
      if (members.length < 2) continue;
      let cx = 0, cy = 0;
      for (const m of members) { cx += m.x; cy += m.y; }
      cx /= members.length;
      cy /= members.length;
      for (const m of members) {
        m.vx += (cx - m.x) * strength * alpha;
        m.vy += (cy - m.y) * strength * alpha;
      }
    }
  }
  force.initialize = function(_nodes) { nodes = _nodes; };
  return force;
}
```

`findRoot(node, edges, nodes)` walks up the edge graph to find the root ancestor. Memoize per frame for performance.

### 3.4 Node Lifecycle

**addNode(state, node)**: Push node to `state.nodes`. Set initial position to canvas center (nucleation point). Call `state.simulation.nodes(state.nodes)` and `reheat(state)`.

**removeNode(state, nodeId)**: Remove from `state.nodes`. Remove all connected edges. Update simulation.

**reheat(state)**: Set `state.simulation.alpha(0.3).restart()` then immediately `.stop()` (we tick manually). This warms the simulation so new nodes settle naturally.

### 3.5 Manual Tick

The simulation is ticked once per animation frame by BrainRenderer:

```javascript
state.simulation.tick();
```

This runs all forces and updates node positions for the current frame. One tick per frame keeps physics in sync with rendering at 60fps.

---

## 4. BrainRenderer

Owns the `<canvas>` element and the `requestAnimationFrame` loop. All visual output goes through this module. HTML overlay elements (tooltip, drawer, etc.) are handled by BrainUI.

### 4.1 Init

```javascript
const BrainRenderer = {
  init(state) { ... },
  tick(state) { ... },     // called by rAF, calls all sub-renders
  resize(state) { ... },
};
```

`init(state)`:
1. Get the canvas element, set to `window.innerWidth x window.innerHeight`.
2. Get 2D context, store in `state.ctx`.
3. Set up `d3.zoom()` on the canvas:
   - `scaleExtent([0.2, 5])`
   - On zoom: update `state.transform`
4. Set up mouse/touch listeners for hover detection and drag.
5. Set `state.transform = d3.zoomIdentity`.
6. Start the render loop: `requestAnimationFrame(loop)`.

### 4.2 Render Loop

```javascript
function loop(timestamp) {
  state.deltaTime = timestamp - state.lastFrameTime;
  state.lastFrameTime = timestamp;
  state.now = timestamp;

  // 1. Step physics
  if (state.simulation) state.simulation.tick();

  // 2. Clear canvas
  const ctx = state.ctx;
  const w = state.canvas.width;
  const h = state.canvas.height;
  ctx.save();
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.fillStyle = '#0a0e1a';
  ctx.fillRect(0, 0, w, h);

  // 3. Draw background noise (subtle)
  drawNoise(ctx, w, h, state.now);

  // 4. Apply zoom/pan transform
  ctx.setTransform(
    state.transform.k, 0, 0, state.transform.k,
    state.transform.x, state.transform.y
  );

  // 5. Draw edges
  for (const edge of state.edges) {
    drawEdge(ctx, edge, state);
  }

  // 6. Draw edge particles
  for (const edge of state.edges) {
    updateAndDrawParticles(ctx, edge, state);
  }

  // 7. Draw nodes
  for (const node of state.nodes) {
    drawNode(ctx, node, state);
  }

  // 8. Draw agent indicators
  for (const agent of state.agents) {
    drawAgentIndicator(ctx, agent, state);
  }

  ctx.restore();

  // 9. Update UI overlays (HTML-based, handled by BrainUI)
  BrainUI.updateOverlays(state);

  requestAnimationFrame(loop);
}
```

### 4.3 Color Palette

| Status | Hex | RGB | Usage |
|---|---|---|---|
| objective / root | `#00d4ff` | 0, 212, 255 | Root/objective nodes, electric blue |
| active | `#ff9500` | 255, 149, 0 | Agent actively working, amber |
| completed | `#00ff88` | 0, 255, 136 | Task done, green |
| blocked | `#ff3366` | 255, 51, 102 | Task blocked, red (pulses) |
| pending | `#445566` | 68, 85, 102 | Waiting, dim gray |

```javascript
const STATUS_COLORS = {
  objective: '#00d4ff',
  active:    '#ff9500',
  completed: '#00ff88',
  blocked:   '#ff3366',
  pending:   '#445566',
};
```

Background: `#0a0e1a` (deep navy-black).
Edge default: `rgba(0, 212, 255, 0.15)` (faint electric blue).
Edge active: `rgba(255, 149, 0, 0.4)` (amber when carrying particles).
Text: `#c8d6e5` (light gray-blue).
HUD text: `#8899aa` (muted).

### 4.4 Node Rendering — drawNode(ctx, node, state)

Each node is an organic circle with a soft outer glow and a breathing animation.

```javascript
function drawNode(ctx, node, state) {
  const color = STATUS_COLORS[node.status] || STATUS_COLORS.pending;

  // Breathing: gentle radius oscillation
  // Period: 3s for root, 4s for others. Amplitude: 2px.
  const breathPeriod = node.root ? 3000 : 4000;
  const breathAmp = 2;
  const breath = Math.sin((state.now + node.pulsePhase) / breathPeriod * Math.PI * 2) * breathAmp;
  const r = node.radius + breath;

  // Outer glow (3 concentric circles with decreasing opacity)
  const glowLayers = [
    { radius: r * 2.5, alpha: 0.03 },
    { radius: r * 1.8, alpha: 0.06 },
    { radius: r * 1.3, alpha: 0.12 },
  ];
  for (const gl of glowLayers) {
    ctx.beginPath();
    ctx.arc(node.x, node.y, gl.radius, 0, Math.PI * 2);
    ctx.fillStyle = hexToRgba(color, gl.alpha);
    ctx.fill();
  }

  // Firing burst (when fireUntil > now)
  if (node.fireUntil > state.now) {
    const fireProgress = 1 - (node.fireUntil - state.now) / 600; // 600ms burst
    const burstRadius = r + fireProgress * 40;
    const burstAlpha = (1 - fireProgress) * 0.5;
    ctx.beginPath();
    ctx.arc(node.x, node.y, burstRadius, 0, Math.PI * 2);
    ctx.strokeStyle = hexToRgba(color, burstAlpha);
    ctx.lineWidth = 2;
    ctx.stroke();
  }

  // Blocked pulse (red throb, faster than breathing)
  if (node.status === 'blocked') {
    const pulseAlpha = 0.3 + Math.sin(state.now / 400) * 0.2;
    ctx.beginPath();
    ctx.arc(node.x, node.y, r * 1.6, 0, Math.PI * 2);
    ctx.fillStyle = hexToRgba('#ff3366', pulseAlpha * 0.15);
    ctx.fill();
  }

  // Core circle
  ctx.beginPath();
  ctx.arc(node.x, node.y, r, 0, Math.PI * 2);
  ctx.fillStyle = hexToRgba(color, 0.85);
  ctx.fill();

  // Inner highlight (top-left, subtle 3D effect)
  ctx.beginPath();
  ctx.arc(node.x - r * 0.25, node.y - r * 0.25, r * 0.5, 0, Math.PI * 2);
  ctx.fillStyle = hexToRgba('#ffffff', 0.08);
  ctx.fill();

  // Label (only if zoomed in enough or node is hovered/selected)
  const effectiveScale = state.transform.k;
  if (effectiveScale > 0.6 || node === state.hoveredNode || node === state.selectedNode) {
    ctx.font = `${Math.max(10, 12 / effectiveScale)}px 'IBM Plex Mono', monospace`;
    ctx.fillStyle = '#c8d6e5';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'top';
    ctx.fillText(node.label, node.x, node.y + r + 6);
  }
}
```

### 4.5 Node Radius by Type

| Type | Base Radius | Notes |
|---|---|---|
| Objective/root | 24px | Largest, anchors the cluster |
| Active task | 16px | Medium, visually prominent |
| Pending task | 12px | Small, recedes |
| Completed task | 14px | Slightly larger than pending, but faded glow |
| Blocked task | 14px | Same size, red pulse draws attention |

### 4.6 Edge Rendering — drawEdge(ctx, edge, state)

Edges are curved bezier lines. The control point is offset perpendicular to the midpoint, creating a gentle arc.

```javascript
function drawEdge(ctx, edge, state) {
  const source = edge.source; // D3 resolves to node object
  const target = edge.target;
  if (!source.x || !target.x) return;

  // Compute control point (perpendicular offset from midpoint)
  const mx = (source.x + target.x) / 2;
  const my = (source.y + target.y) / 2;
  const dx = target.x - source.x;
  const dy = target.y - source.y;
  const len = Math.sqrt(dx * dx + dy * dy) || 1;
  const offset = len * 0.15; // curve magnitude: 15% of edge length
  // Perpendicular direction
  const px = -dy / len * offset;
  const py = dx / len * offset;
  const cx = mx + px;
  const cy = my + py;

  // Determine color and opacity
  const hasParticles = edge.particles.length > 0;
  const baseAlpha = hasParticles ? 0.35 : 0.1 + edge.strength * 0.1;
  const color = hasParticles ? 'rgba(255, 149, 0, ' + baseAlpha + ')'
                             : 'rgba(0, 212, 255, ' + baseAlpha + ')';

  ctx.beginPath();
  ctx.moveTo(source.x, source.y);
  ctx.quadraticCurveTo(cx, cy, target.x, target.y);
  ctx.strokeStyle = color;
  ctx.lineWidth = hasParticles ? 1.5 : 0.8;
  ctx.stroke();
}
```

### 4.7 Edge Particles — updateAndDrawParticles(ctx, edge, state)

Particles are small glowing dots that travel along an edge. They represent messages or status changes flowing between nodes.

```javascript
function updateAndDrawParticles(ctx, edge, state) {
  const source = edge.source;
  const target = edge.target;
  if (!source.x || !target.x) return;

  // Compute the same control point as drawEdge
  const mx = (source.x + target.x) / 2;
  const my = (source.y + target.y) / 2;
  const dx = target.x - source.x;
  const dy = target.y - source.y;
  const len = Math.sqrt(dx * dx + dy * dy) || 1;
  const offset = len * 0.15;
  const px = -dy / len * offset;
  const py = dx / len * offset;
  const cpx = mx + px;
  const cpy = my + py;

  for (let i = edge.particles.length - 1; i >= 0; i--) {
    const p = edge.particles[i];

    // Advance particle
    p.t += p.speed * (state.deltaTime / 1000);

    if (p.t >= 1.0) {
      // Particle arrived: trigger a firing burst on the target node
      target.fireUntil = state.now + 600; // 600ms burst animation
      edge.particles.splice(i, 1);
      continue;
    }

    // Quadratic bezier position at t
    const t = p.t;
    const it = 1 - t;
    const x = it * it * source.x + 2 * it * t * cpx + t * t * target.x;
    const y = it * it * source.y + 2 * it * t * cpy + t * t * target.y;

    // Draw particle with glow
    ctx.beginPath();
    ctx.arc(x, y, 3, 0, Math.PI * 2);
    ctx.fillStyle = p.color || '#ff9500';
    ctx.fill();

    // Glow
    ctx.beginPath();
    ctx.arc(x, y, 8, 0, Math.PI * 2);
    ctx.fillStyle = hexToRgba(p.color || '#ff9500', 0.15);
    ctx.fill();
  }
}
```

**Particle speed**: `0.8` (traverses edge in ~1.25 seconds). Adjust per edge length if needed.

### 4.8 Background Noise — drawNoise(ctx, w, h, time)

Subtle animated noise texture on the background. Gives the brain a living, organic feel without being distracting.

Implementation: pre-generate a 128x128 ImageData buffer of random alpha values (range 0-8) on init. Each frame, draw it tiled at low opacity with a slow offset drift.

```javascript
let noiseImageData = null;

function initNoise(ctx) {
  noiseImageData = ctx.createImageData(128, 128);
  const d = noiseImageData.data;
  for (let i = 0; i < d.length; i += 4) {
    const v = Math.random() * 255;
    d[i] = v;     // R
    d[i+1] = v;   // G
    d[i+2] = v;   // B
    d[i+3] = Math.random() * 8; // A: very faint (0-8 out of 255)
  }
}

function drawNoise(ctx, w, h, time) {
  if (!noiseImageData) return;
  // Tile the noise pattern across the canvas
  // Shift by a slow offset for organic movement
  const ox = Math.floor((time / 200) % 128);
  const oy = Math.floor((time / 300) % 128);
  for (let x = -128; x < w + 128; x += 128) {
    for (let y = -128; y < h + 128; y += 128) {
      ctx.putImageData(noiseImageData, x + ox, y + oy);
    }
  }
}
```

Performance note: `putImageData` ignores the current transform. The noise is drawn before `ctx.setTransform()` so it stays fixed to the viewport. For canvases > 2000px, tile in a loop. The 128x128 source is small enough to be fast.

### 4.9 Zoom and Pan

D3 zoom behavior applied to the canvas:

```javascript
function initZoom(state) {
  const zoom = d3.zoom()
    .scaleExtent([0.2, 5])
    .on('zoom', (event) => {
      state.transform = event.transform;
    });

  d3.select(state.canvas).call(zoom);
}
```

The transform is applied in the render loop via `ctx.setTransform()`. All node positions are in world space. Mouse coordinates must be converted from screen to world space for hit testing:

```javascript
function screenToWorld(state, sx, sy) {
  return [
    (sx - state.transform.x) / state.transform.k,
    (sy - state.transform.y) / state.transform.k,
  ];
}
```

### 4.10 Hit Testing

On `mousemove`, convert mouse position to world space and find the nearest node within its radius:

```javascript
function findNodeAtPoint(state, wx, wy) {
  for (let i = state.nodes.length - 1; i >= 0; i--) {
    const n = state.nodes[i];
    const dx = wx - n.x;
    const dy = wy - n.y;
    if (dx * dx + dy * dy < (n.radius + 4) * (n.radius + 4)) {
      return n;
    }
  }
  return null;
}
```

Reverse iteration so nodes drawn last (on top) are hit first.

### 4.11 Canvas Resize

On `window.resize`:

```javascript
function resize(state) {
  state.canvas.width = window.innerWidth;
  state.canvas.height = window.innerHeight;
  if (state.simulation) {
    state.simulation.force('center', d3.forceCenter(
      state.canvas.width / 2,
      state.canvas.height / 2
    ).strength(0.03));
    BrainSimulation.reheat(state);
  }
}
```

Listen via `window.addEventListener('resize', () => BrainRenderer.resize(state))`.

### 4.12 Agent Indicator — drawAgentIndicator(ctx, agent, state)

A small colored ring around the node the agent is currently working on.

```javascript
function drawAgentIndicator(ctx, agent, state) {
  if (!agent.currentNodeId) return;
  const node = state.nodes.find(n => n.id === agent.currentNodeId);
  if (!node) return;

  const r = node.radius + 6;
  // Animated dashed ring
  const dashOffset = (state.now / 50) % (Math.PI * 2);
  ctx.beginPath();
  ctx.arc(node.x, node.y, r, 0, Math.PI * 2);
  ctx.strokeStyle = agent.color || '#ff9500';
  ctx.lineWidth = 2;
  ctx.setLineDash([4, 4]);
  ctx.lineDashOffset = dashOffset;
  ctx.stroke();
  ctx.setLineDash([]);
}
```

---

## 5. BrainUI

HTML/CSS overlay elements positioned on top of the canvas. These use absolute positioning and are updated each frame (or on state change) by `BrainUI.updateOverlays(state)`.

### 5.1 Init

```javascript
const BrainUI = {
  init(state) { ... },
  updateOverlays(state) { ... },
  showDrawer(state, node) { ... },
  hideDrawer(state) { ... },
  addActivity(state, text, color) { ... },
};
```

`init(state)`: cache DOM references to overlay elements. Set up event listeners for the input bar and drawer close button.

### 5.2 CSS Foundation

```css
* { margin: 0; padding: 0; box-sizing: border-box; }
html, body { width: 100%; height: 100%; overflow: hidden; background: #0a0e1a; }
canvas { display: block; position: absolute; top: 0; left: 0; }

/* All overlays use absolute positioning */
.overlay {
  position: absolute;
  font-family: 'IBM Plex Mono', monospace;
  color: #c8d6e5;
  pointer-events: none; /* pass clicks through to canvas by default */
}
.overlay.interactive { pointer-events: auto; } /* elements that need clicks */
```

### 5.3 HUD (Top-Left)

Displays aggregate stats. Always visible.

```html
<div id="hud" class="overlay" style="top: 24px; left: 24px;">
  <div id="hud-agents" style="font-size: 11px; color: #8899aa;"></div>
  <div id="hud-tasks" style="font-size: 11px; color: #8899aa; margin-top: 4px;"></div>
  <div id="hud-objective" style="font-size: 13px; color: #00d4ff; margin-top: 8px;"></div>
  <canvas id="hud-heartbeat" width="120" height="24" style="margin-top: 8px;"></canvas>
</div>
```

**HUD content**:
- Line 1: `AGENTS 3 active / 1 idle`
- Line 2: `TASKS 12 total / 4 active / 6 done / 2 blocked`
- Line 3: objective label (largest font, electric blue)
- Line 4: heartbeat waveform (tiny canvas, see below)

**Heartbeat waveform**: A 120x24 canvas showing a scrolling ECG-style line. Each WebSocket message adds a blip. The waveform scrolls left continuously. When no messages arrive, the line flatlines. This gives an at-a-glance indication of system activity.

```javascript
function updateHeartbeat(hbCtx, state) {
  // Shift existing content left by 1px
  const imageData = hbCtx.getImageData(1, 0, 119, 24);
  hbCtx.fillStyle = '#0a0e1a';
  hbCtx.fillRect(0, 0, 120, 24);
  hbCtx.putImageData(imageData, 0, 0);

  // Draw new column at x=119
  // heartbeatValue is set to 1.0 on WS message, decays toward 0
  const v = state._heartbeatValue || 0;
  const y = 12 - v * 10;
  hbCtx.fillStyle = '#00d4ff';
  hbCtx.fillRect(119, Math.min(y, 12), 1, Math.abs(y - 12) + 1);

  // Baseline
  hbCtx.fillStyle = 'rgba(0, 212, 255, 0.2)';
  hbCtx.fillRect(119, 12, 1, 1);

  // Decay
  state._heartbeatValue = (state._heartbeatValue || 0) * 0.85;
}
```

Call `updateHeartbeat` every 50ms (independent of render loop, via `setInterval`).

### 5.4 Input Bar (Top-Center)

A text input for entering objectives. Centered horizontally, offset from top.

```html
<div id="input-bar" class="overlay interactive"
     style="top: 24px; left: 50%; transform: translateX(-50%); width: 480px;">
  <input id="objective-input" type="text"
         placeholder="describe the objective..."
         autocomplete="off"
         style="
           width: 100%;
           padding: 10px 16px;
           font-family: 'IBM Plex Mono', monospace;
           font-size: 14px;
           background: rgba(10, 14, 26, 0.8);
           border: 1px solid #1a2235;
           border-radius: 8px;
           color: #c8d6e5;
           outline: none;
           transition: border-color 0.3s, box-shadow 0.3s;
         " />
</div>
```

**Focus effect**: On focus, border becomes `#00d4ff` with `box-shadow: 0 0 20px rgba(0, 212, 255, 0.15)`. On blur, reverts to `#1a2235`.

**Submit**: On Enter keypress, the input value is passed to `BrainAPI.decompose(state, value)`. The input is cleared and blurred.

### 5.5 Tooltip (Floating Near Cursor)

Shows node label and agent name on hover. Follows the mouse with a small offset.

```html
<div id="tooltip" class="overlay"
     style="display: none; padding: 6px 10px; background: rgba(10, 14, 26, 0.9);
            border: 1px solid #1a2235; border-radius: 4px; font-size: 11px;
            white-space: nowrap; z-index: 100;">
</div>
```

**Update logic** (in `updateOverlays`):

```javascript
if (state.hoveredNode) {
  tooltip.style.display = 'block';
  tooltip.style.left = (state.mouseX + 14) + 'px';
  tooltip.style.top = (state.mouseY - 8) + 'px';
  tooltip.innerHTML = `<span style="color:${STATUS_COLORS[state.hoveredNode.status]}">${state.hoveredNode.label}</span>`
    + (state.hoveredNode.agent ? `<br><span style="color:#8899aa">${state.hoveredNode.agent}</span>` : '');
} else {
  tooltip.style.display = 'none';
}
```

### 5.6 Detail Drawer (Right Edge)

A slide-in panel showing full details of the selected node. Opens on node click, closes on X button or clicking empty canvas.

```html
<div id="drawer" class="overlay interactive"
     style="
       top: 0; right: -360px; width: 360px; height: 100%;
       background: rgba(10, 14, 26, 0.95);
       border-left: 1px solid #1a2235;
       padding: 24px;
       transition: right 0.3s ease;
       overflow-y: auto;
       z-index: 200;
     ">
  <button id="drawer-close"
          style="position: absolute; top: 12px; right: 12px; background: none;
                 border: none; color: #8899aa; font-size: 18px; cursor: pointer;">x</button>
  <div id="drawer-content"></div>
</div>
```

**Open**: Set `right: 0`. Populate `#drawer-content` with:

```
LABEL               (color-coded by status, 16px)
STATUS: active      (11px, status color)
AGENT: architect    (11px, agent color)
---
DESCRIPTION         (13px, light gray, preserving line breaks)
---
BLOCKS: #3, #5      (11px, clickable links)
BLOCKED BY: #1      (11px, clickable links)
```

**Close**: Set `right: -360px`. Clear `state.selectedNode`.

### 5.7 Activity Feed (Bottom-Right)

A scrolling log of recent events. Each entry appears with a brief glow, then fades to low opacity.

```html
<div id="activity-feed" class="overlay"
     style="
       bottom: 24px; right: 24px; width: 320px; max-height: 300px;
       overflow: hidden; font-size: 11px;
     ">
</div>
```

**Entry rendering**: Each entry is a `<div>` with a CSS animation.

```css
@keyframes feed-entry {
  0%   { opacity: 0; transform: translateY(8px); }
  10%  { opacity: 1; transform: translateY(0); }
  100% { opacity: 0.4; transform: translateY(0); }
}
.feed-entry {
  padding: 3px 0;
  animation: feed-entry 5s ease forwards;
  color: #8899aa;
}
.feed-entry .highlight {
  color: #c8d6e5;
}
```

**addActivity(state, text, color)**: Prepend a new entry to `#activity-feed`. Remove entries beyond 50. Format example:

```
13:38:05  architect claimed "Write ARCHITECTURE.md"
13:37:52  task #3 → blocked
13:37:41  message: team-lead → architect
```

The timestamp is `HH:MM:SS`. The colored span wraps the agent name or key action.

### 5.8 Connection Status

A small indicator dot in the top-right corner showing WebSocket connection state.

```html
<div id="ws-status" class="overlay"
     style="top: 24px; right: 24px; font-size: 10px;">
  <span id="ws-dot" style="display: inline-block; width: 6px; height: 6px;
        border-radius: 50%; margin-right: 6px;"></span>
  <span id="ws-label"></span>
</div>
```

Green dot + "connected" when `state.wsConnected`. Red dot + "disconnected" otherwise.

---

## 6. BrainData

Bridges the backend REST API and WebSocket to the graph state. Seeds the graph on load, applies live updates.

### 6.1 Init

```javascript
const BrainData = {
  init(state) { ... },
  seedFromAPI(state) { ... },
  connectWebSocket(state) { ... },
  handleEvent(state, event) { ... },
  seedDemoData(state) { ... },
};
```

`init(state)`:
1. Call `seedFromAPI(state)`.
2. Call `connectWebSocket(state)`.
3. If both fail (no backend), set `state.demoMode = true` and call `seedDemoData(state)`.

### 6.2 Seed from REST API

```javascript
async function seedFromAPI(state) {
  try {
    const res = await fetch('/api/v1/teams');
    if (!res.ok) throw new Error(res.status);
    const teams = await res.json();

    for (const team of teams) {
      // Create root node for the team
      const rootNode = makeNode({
        id: 'team:' + team.name,
        label: team.name,
        description: team.description || '',
        status: 'objective',
        root: true,
        radius: 24,
      });
      BrainSimulation.addNode(state, rootNode);

      // Fetch tasks for this team
      const taskRes = await fetch('/api/v1/teams/' + team.name + '/tasks');
      if (taskRes.ok) {
        const tasks = await taskRes.json();
        for (const task of tasks) {
          const taskNode = makeNode({
            id: task.id,
            label: task.subject,
            description: task.description || '',
            status: mapTaskStatus(task.status, task.owner),
            agent: task.owner || null,
            radius: radiusForStatus(task.status),
            blockedBy: task.blockedBy || [],
            blocks: task.blocks || [],
          });
          BrainSimulation.addNode(state, taskNode);

          // Edge from team root to task
          BrainSimulation.addEdge(state, {
            source: rootNode.id,
            target: taskNode.id,
            strength: 0.5,
            particles: [],
          });

          // Edges for task dependencies
          for (const depId of (task.blockedBy || [])) {
            BrainSimulation.addEdge(state, {
              source: depId,
              target: taskNode.id,
              strength: 0.7,
              particles: [],
            });
          }
        }
      }

      // Register agents
      if (team.members) {
        for (const member of team.members) {
          state.agents.push({
            id: member.name,
            color: member.color || '#ff9500',
            status: 'idle',
            currentNodeId: null,
          });
        }
      }
    }
  } catch (e) {
    console.warn('No backend available:', e.message);
    return false;
  }
  return true;
}
```

**Status mapping**:

```javascript
function mapTaskStatus(backendStatus, owner) {
  if (backendStatus === 'completed') return 'completed';
  if (backendStatus === 'blocked') return 'blocked';
  if (backendStatus === 'in_progress' && owner) return 'active';
  return 'pending';
}

function radiusForStatus(status) {
  switch (status) {
    case 'objective': return 24;
    case 'in_progress': return 16;
    case 'completed': return 14;
    case 'blocked': return 14;
    default: return 12;
  }
}
```

### 6.3 WebSocket Connection

```javascript
function connectWebSocket(state) {
  const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
  const url = protocol + '//' + location.host + '/ws';

  state.ws = new WebSocket(url);

  state.ws.onopen = () => {
    state.wsConnected = true;
    state.wsReconnectDelay = 1000;
    BrainUI.addActivity(state, 'connected to backend', '#00ff88');
  };

  state.ws.onclose = () => {
    state.wsConnected = false;
    BrainUI.addActivity(state, 'disconnected from backend', '#ff3366');
    // Reconnect with exponential backoff
    setTimeout(() => connectWebSocket(state), state.wsReconnectDelay);
    state.wsReconnectDelay = Math.min(state.wsReconnectDelay * 2, 30000);
  };

  state.ws.onmessage = (event) => {
    state._heartbeatValue = 1.0; // spike the heartbeat
    try {
      const data = JSON.parse(event.data);
      if (data.type === 'pong') return;
      handleEvent(state, data);
    } catch (e) {
      console.warn('WS parse error:', e);
    }
  };

  // Respond to server pings
  // Note: browser WebSocket API handles ping/pong at protocol level.
  // If server sends JSON {"type":"ping"}, respond:
  state.ws.addEventListener('message', (event) => {
    try {
      const d = JSON.parse(event.data);
      if (d.type === 'ping') {
        state.ws.send(JSON.stringify({ type: 'pong' }));
      }
    } catch (e) { /* ignore */ }
  });
}
```

### 6.4 Event Handling

Maps backend WebSocket events to graph mutations and visual effects.

```javascript
function handleEvent(state, event) {
  switch (event.type) {

    case 'team_update':
    case 'team_created':
    case 'team_updated': {
      const teamId = 'team:' + event.team;
      let rootNode = state.nodes.find(n => n.id === teamId);
      if (!rootNode) {
        rootNode = makeNode({
          id: teamId,
          label: event.team,
          status: 'objective',
          root: true,
          radius: 24,
        });
        BrainSimulation.addNode(state, rootNode);
      }
      // Update agents from members list
      if (event.payload && event.payload.members) {
        for (const member of event.payload.members) {
          let agent = state.agents.find(a => a.id === member.name);
          if (!agent) {
            agent = { id: member.name, color: member.color || '#ff9500', status: 'idle', currentNodeId: null };
            state.agents.push(agent);
          }
          agent.color = member.color || agent.color;
        }
      }
      BrainUI.addActivity(state, `team "${event.team}" updated`, '#00d4ff');
      break;
    }

    case 'task_update':
    case 'task_created':
    case 'task_updated': {
      const taskId = event.taskId || (event.payload && event.payload.id);
      if (!taskId) break;
      let node = state.nodes.find(n => n.id === taskId);
      const payload = event.payload || {};
      const status = mapTaskStatus(payload.status, payload.owner);

      if (!node) {
        // New task: create node
        node = makeNode({
          id: taskId,
          label: payload.subject || 'Task ' + taskId,
          description: payload.description || '',
          status: status,
          agent: payload.owner || null,
          radius: radiusForStatus(payload.status),
          blockedBy: payload.blockedBy || [],
          blocks: payload.blocks || [],
        });
        BrainSimulation.addNode(state, node);

        // Edge to team root
        const teamId = 'team:' + event.team;
        if (state.nodes.find(n => n.id === teamId)) {
          BrainSimulation.addEdge(state, {
            source: teamId, target: taskId, strength: 0.5, particles: [],
          });
        }

        // Dependency edges
        for (const depId of (payload.blockedBy || [])) {
          BrainSimulation.addEdge(state, {
            source: depId, target: taskId, strength: 0.7, particles: [],
          });
        }

        BrainUI.addActivity(state, `task "${payload.subject || taskId}" created`, '#00d4ff');
      } else {
        // Existing task: update properties
        const oldStatus = node.status;
        node.status = status;
        node.label = payload.subject || node.label;
        node.description = payload.description || node.description;
        node.agent = payload.owner || node.agent;
        node.radius = radiusForStatus(payload.status);
        node.blockedBy = payload.blockedBy || node.blockedBy;
        node.blocks = payload.blocks || node.blocks;

        // Status change triggers firing animation
        if (oldStatus !== node.status) {
          node.fireUntil = state.now + 600;
        }

        // Update agent assignment
        if (payload.owner) {
          const agent = state.agents.find(a => a.id === payload.owner);
          if (agent) agent.currentNodeId = taskId;
        }

        BrainUI.addActivity(state,
          `task "${node.label}" → ${payload.status}`,
          STATUS_COLORS[node.status]
        );
      }
      break;
    }

    case 'task_deleted': {
      const taskId = event.taskId || (event.payload && event.payload.id);
      if (taskId) {
        BrainSimulation.removeNode(state, taskId);
        BrainUI.addActivity(state, `task ${taskId} removed`, '#445566');
      }
      break;
    }

    case 'agent_status': {
      const agentName = event.agent || (event.payload && event.payload.name);
      if (!agentName) break;
      let agent = state.agents.find(a => a.id === agentName);
      if (!agent) {
        agent = { id: agentName, color: '#ff9500', status: 'idle', currentNodeId: null };
        state.agents.push(agent);
      }
      const newStatus = event.payload.status === 'running' ? 'working' : (event.payload.status || 'idle');
      agent.status = newStatus;

      // Firing animation on the agent's current node
      if (agent.currentNodeId) {
        const node = state.nodes.find(n => n.id === agent.currentNodeId);
        if (node) node.fireUntil = state.now + 600;
      }

      BrainUI.addActivity(state, `${agentName} → ${agent.status}`, agent.color);
      break;
    }

    case 'message': {
      const from = event.payload && event.payload.from;
      const to = event.payload && event.payload.to;
      if (!from || !to) break;

      // Find source and target nodes (by agent's current node)
      const fromAgent = state.agents.find(a => a.id === from);
      const toAgent = state.agents.find(a => a.id === to);
      const fromNodeId = fromAgent && fromAgent.currentNodeId;
      const toNodeId = toAgent && toAgent.currentNodeId;

      if (fromNodeId && toNodeId && fromNodeId !== toNodeId) {
        // Find or create a temporary edge and send a particle
        let edge = state.edges.find(e =>
          (e.source.id || e.source) === fromNodeId && (e.target.id || e.target) === toNodeId
        );
        if (!edge) {
          edge = { source: fromNodeId, target: toNodeId, strength: 0.3, particles: [] };
          BrainSimulation.addEdge(state, edge);
        }
        edge.particles.push({ t: 0, speed: 0.8, color: fromAgent.color || '#ff9500' });
      }

      BrainUI.addActivity(state, `${from} → ${to}: message`, '#c8d6e5');
      break;
    }

    default:
      console.log('Unknown event type:', event.type);
  }
}
```

### 6.5 Demo Mode

If no backend is available, generate a synthetic graph to demonstrate the visualization.

```javascript
function seedDemoData(state) {
  BrainUI.addActivity(state, 'demo mode — no backend detected', '#ff9500');

  // Root objective
  const root = makeNode({
    id: 'objective-1',
    label: 'Build dashboard',
    status: 'objective',
    root: true,
    radius: 24,
  });
  BrainSimulation.addNode(state, root);

  // 15 task nodes with varied statuses
  const demoTasks = [
    { id: 't1', label: 'Design API schema',   status: 'completed', agent: 'architect' },
    { id: 't2', label: 'Set up database',      status: 'completed', agent: 'backend' },
    { id: 't3', label: 'Auth middleware',       status: 'active',    agent: 'backend' },
    { id: 't4', label: 'REST endpoints',        status: 'active',    agent: 'backend' },
    { id: 't5', label: 'WebSocket hub',         status: 'active',    agent: 'infra' },
    { id: 't6', label: 'Canvas renderer',       status: 'pending',   agent: null },
    { id: 't7', label: 'Force simulation',      status: 'pending',   agent: null },
    { id: 't8', label: 'UI overlays',           status: 'pending',   agent: null },
    { id: 't9', label: 'Event mapping',         status: 'blocked',   agent: null },
    { id: 't10', label: 'Input handling',       status: 'pending',   agent: null },
    { id: 't11', label: 'Deploy to cluster',    status: 'blocked',   agent: null },
    { id: 't12', label: 'Write tests',          status: 'pending',   agent: 'tester' },
    { id: 't13', label: 'Load testing',         status: 'pending',   agent: null },
    { id: 't14', label: 'Documentation',        status: 'pending',   agent: null },
    { id: 't15', label: 'CI pipeline',          status: 'active',    agent: 'infra' },
  ];

  const demoEdges = [
    // Root → top-level tasks
    ['objective-1', 't1'], ['objective-1', 't2'], ['objective-1', 't15'],
    // Dependencies
    ['t1', 't3'], ['t1', 't4'], ['t2', 't3'], ['t2', 't4'],
    ['t3', 't5'], ['t4', 't5'],
    ['t5', 't6'], ['t5', 't7'], ['t5', 't8'],
    ['t6', 't9'], ['t7', 't9'],
    ['t9', 't10'], ['t9', 't11'],
    ['t4', 't12'], ['t12', 't13'],
    ['t11', 't14'],
  ];

  for (const task of demoTasks) {
    const node = makeNode({
      id: task.id,
      label: task.label,
      status: task.status,
      agent: task.agent,
      radius: radiusForStatus(task.status === 'active' ? 'in_progress' : task.status),
    });
    BrainSimulation.addNode(state, node);
  }

  for (const [src, tgt] of demoEdges) {
    BrainSimulation.addEdge(state, {
      source: src, target: tgt, strength: 0.6, particles: [],
    });
  }

  // Demo agents
  state.agents.push(
    { id: 'architect', color: '#00d4ff', status: 'done',    currentNodeId: 't1' },
    { id: 'backend',   color: '#ff9500', status: 'working', currentNodeId: 't4' },
    { id: 'infra',     color: '#aa66ff', status: 'working', currentNodeId: 't5' },
    { id: 'tester',    color: '#00ff88', status: 'idle',    currentNodeId: 't12' },
  );

  // Periodic demo particles
  setInterval(() => {
    if (!state.demoMode) return;
    // Pick a random edge and send a particle
    if (state.edges.length > 0) {
      const edge = state.edges[Math.floor(Math.random() * state.edges.length)];
      const colors = ['#00d4ff', '#ff9500', '#aa66ff', '#00ff88'];
      edge.particles.push({
        t: 0,
        speed: 0.6 + Math.random() * 0.4,
        color: colors[Math.floor(Math.random() * colors.length)],
      });
    }
  }, 2000);
}
```

---

## 7. BrainAPI

Handles the objective decomposition flow: user types an objective, it is sent to the Anthropic API (via the backend proxy), and the response creates new nodes.

### 7.1 Init

```javascript
const BrainAPI = {
  init(state) { ... },
  decompose(state, objective) { ... },
};
```

`init(state)`: no-op. The module is stateless.

### 7.2 Decompose Objective

```javascript
async function decompose(state, objective) {
  BrainUI.addActivity(state, `decomposing: "${objective}"`, '#00d4ff');

  // Create the root objective node immediately
  const rootId = 'obj-' + Date.now();
  const rootNode = makeNode({
    id: rootId,
    label: objective,
    status: 'objective',
    root: true,
    radius: 24,
  });
  BrainSimulation.addNode(state, rootNode);

  try {
    const res = await fetch('/api/v1/decompose', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ objective }),
    });

    if (!res.ok) throw new Error('Decompose failed: ' + res.status);
    const result = await res.json();

    // Expected response shape:
    // {
    //   tasks: [
    //     { id: "1", subject: "...", description: "...", blockedBy: ["2"] },
    //     ...
    //   ]
    // }

    // Nucleation sequence: add nodes with staggered timing
    const tasks = result.tasks || [];
    for (let i = 0; i < tasks.length; i++) {
      const task = tasks[i];
      setTimeout(() => {
        const node = makeNode({
          id: task.id,
          label: task.subject,
          description: task.description || '',
          status: 'pending',
          radius: 12,
          blockedBy: task.blockedBy || [],
        });
        BrainSimulation.addNode(state, node);

        // Edge from root to this task
        BrainSimulation.addEdge(state, {
          source: rootId, target: task.id, strength: 0.5, particles: [],
        });

        // Dependency edges
        for (const depId of (task.blockedBy || [])) {
          BrainSimulation.addEdge(state, {
            source: depId, target: task.id, strength: 0.7, particles: [],
          });
        }

        BrainUI.addActivity(state, `spawned: "${task.subject}"`, '#00d4ff');

        // Also POST /api/v1/spawn to create the task in the backend
        fetch('/api/v1/teams/' + (state._activeTeam || 'default') + '/tasks', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            subject: task.subject,
            description: task.description || '',
            blockedBy: task.blockedBy || [],
          }),
        }).catch(e => console.warn('Failed to create backend task:', e));

      }, i * 200); // 200ms stagger between node spawns
    }

  } catch (e) {
    console.error('Decompose error:', e);
    BrainUI.addActivity(state, 'decomposition failed: ' + e.message, '#ff3366');
    // The root node stays as a placeholder
  }
}
```

**Nucleation visual**: New nodes spawn at the canvas center (BrainSimulation sets initial x/y to center). The 200ms stagger between spawns creates a "blooming" effect as D3 forces push nodes outward. Each new node triggers a reheat of the simulation.

### 7.3 Backend Proxy Requirement

The `/api/v1/decompose` endpoint is handled by the Go backend. It proxies to the Anthropic `/v1/messages` API with a structured prompt requesting JSON output of `{tasks: [{id, subject, description, blockedBy}]}`. The frontend never holds the API key.

If the backend does not implement `/api/v1/decompose` yet, `BrainAPI.decompose` falls back to creating a single root node with no children and logging the error.

---

## 8. Helper Functions

Shared utilities used across modules.

```javascript
function makeNode(overrides) {
  return {
    id: overrides.id || 'node-' + Date.now() + '-' + Math.random().toString(36).slice(2, 6),
    label: overrides.label || 'untitled',
    description: overrides.description || '',
    status: overrides.status || 'pending',
    agent: overrides.agent || null,
    agentColor: overrides.agentColor || null,
    x: overrides.x || (state.canvas ? state.canvas.width / 2 : 400),
    y: overrides.y || (state.canvas ? state.canvas.height / 2 : 300),
    vx: 0,
    vy: 0,
    fx: overrides.fx || null,
    fy: overrides.fy || null,
    root: overrides.root || false,
    radius: overrides.radius || 12,
    pulsePhase: Math.random() * Math.PI * 2,
    fireUntil: 0,
    spawnedAt: Date.now(),
    blockedBy: overrides.blockedBy || [],
    blocks: overrides.blocks || [],
  };
}

function hexToRgba(hex, alpha) {
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  return 'rgba(' + r + ',' + g + ',' + b + ',' + alpha + ')';
}

function findRoot(node, edges, nodes) {
  // Walk up parent edges to find root. Simple BFS.
  const visited = new Set();
  let current = node;
  while (current && !current.root) {
    visited.add(current.id);
    const parentEdge = edges.find(e =>
      (e.target.id || e.target) === current.id && !visited.has(e.source.id || e.source)
    );
    if (!parentEdge) break;
    const parentId = parentEdge.source.id || parentEdge.source;
    current = nodes.find(n => n.id === parentId);
    if (!current) break;
  }
  return current ? current.id : node.id;
}
```

---

## 9. Boot Sequence

The `<script>` block ends with:

```javascript
document.addEventListener('DOMContentLoaded', () => {
  // 1. Set up canvas
  state.canvas = document.getElementById('brain');
  state.ctx = state.canvas.getContext('2d');
  state.transform = d3.zoomIdentity;

  // 2. Init modules (order matters)
  BrainRenderer.init(state);   // sets canvas size, inits zoom, starts rAF loop
  BrainSimulation.init(state); // creates D3 force simulation
  BrainUI.init(state);         // caches DOM refs, sets up input listeners
  BrainAPI.init(state);        // no-op for now
  BrainData.init(state);       // fetches /api/teams, connects WS, or enters demo mode

  // 3. Resize handler
  window.addEventListener('resize', () => BrainRenderer.resize(state));
});
```

---

## 10. Mouse Interaction Flow

### Hover
1. `mousemove` on canvas → convert to world coords via `screenToWorld()`.
2. Call `findNodeAtPoint()`.
3. Set `state.hoveredNode` (or null).
4. BrainUI renders tooltip in `updateOverlays()`.

### Click
1. `click` on canvas → if `state.hoveredNode` exists, set `state.selectedNode = state.hoveredNode`.
2. BrainUI opens the drawer with node details.
3. If click is on empty canvas and drawer is open, close drawer.

### Drag
1. `mousedown` on canvas → if `hoveredNode`, set `state.draggingNode = hoveredNode`.
2. Set `node.fx = node.x; node.fy = node.y` (pin the node).
3. `mousemove` while dragging → update `node.fx, node.fy` to world mouse position.
4. `mouseup` → clear `state.draggingNode`. Set `node.fx = null; node.fy = null` (unpin).
5. Reheat simulation so the node settles naturally.

Dragging must be distinguished from zoom/pan (which is handled by D3 zoom). Use a threshold: if mouse moves > 3px from mousedown, it is a drag. If mousedown was on a node, drag the node. If mousedown was on empty space, D3 zoom handles pan.

To avoid conflict, call `event.stopPropagation()` during node drag to prevent D3 zoom from panning simultaneously.

---

## 11. Animation Timing Reference

| Animation | Duration | Easing | Trigger |
|---|---|---|---|
| Node breathing | 3s (root), 4s (others) | sin wave | Continuous |
| Firing burst | 600ms | Linear decay | Status change, particle arrival |
| Blocked pulse | 400ms period | sin wave | Continuous while blocked |
| Edge particle | ~1250ms (speed 0.8) | Linear | Message event, demo timer |
| Drawer slide | 300ms | ease (CSS) | Node click |
| Feed entry appear | 5s total | ease (CSS keyframe) | New activity |
| Heartbeat blip | Immediate spike, 85% decay/frame | Exponential decay | WS message |
| Nucleation stagger | 200ms between nodes | Linear delay | Decompose response |

---

## 12. Performance Budget

Target: 60fps with 200 nodes on a 1080p canvas.

| Component | Budget | Strategy |
|---|---|---|
| D3 force tick | < 4ms | One tick per frame. alphaMin > 0 keeps simulation alive at low cost. |
| Canvas clear + noise | < 1ms | Single fillRect. Noise is 128x128 tiles, pre-generated. |
| Edge rendering | < 2ms | Simple quadratic bezier. No shadows. |
| Particle update | < 1ms | Linear interpolation, splice on completion. |
| Node rendering | < 4ms | 3 glow layers + 1 fill + conditional label. No shadows, no gradients. |
| Hit testing | < 1ms | Linear scan, reverse order. Spatial index not needed for 200 nodes. |
| UI overlay update | < 1ms | DOM updates only on state change (dirty check). |
| **Total** | **< 14ms** | Leaves 2.7ms margin under 16.67ms frame budget. |

If node count exceeds 500, consider:
- Skip glow layers for nodes outside viewport.
- Reduce collision iterations to 1.
- Disable noise texture.
- Only render labels for hovered/selected nodes.

---

## 13. Integration Contract

Each module exposes:

| Module | init() | Update functions | Called by |
|---|---|---|---|
| BrainSimulation | Creates D3 force simulation | `addNode`, `removeNode`, `addEdge`, `removeEdge`, `reheat` | BrainData (on events), BrainAPI (on decompose) |
| BrainRenderer | Sets up canvas, zoom, starts rAF loop | `tick` (owns the loop), `resize` | Self (rAF), window resize |
| BrainUI | Caches DOM refs, sets up listeners | `updateOverlays`, `showDrawer`, `hideDrawer`, `addActivity` | BrainRenderer (each frame), BrainData (on events) |
| BrainData | Fetches initial state, connects WS | `handleEvent`, `seedDemoData` | WebSocket onmessage |
| BrainAPI | No-op | `decompose` | Input bar submit |

**Data flow**: Backend → BrainData → BrainSimulation (graph mutations) + BrainUI (activity feed) → BrainRenderer (visual output).

**No circular dependencies**. BrainRenderer reads state but never writes graph data. BrainData and BrainAPI write graph data but never render. BrainUI reads state for overlays and writes only UI state (drawerOpen, activityLog).
