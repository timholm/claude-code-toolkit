// WorkCenter Brain Interface — Canvas Engine
// BrainSimulation: D3 force simulation, node/edge lifecycle, physics
// BrainRenderer: Canvas rendering at 60fps, zoom/pan, hit testing
//
// These two modules operate on the shared `state` object.
// They do NOT own the state — the boot sequence in index.html creates it.

// --- Shared helpers ---

const STATUS_COLORS = {
  objective: '#00d4ff',
  active:    '#ff9500',
  completed: '#00ff88',
  blocked:   '#ff3366',
  pending:   '#445566',
};

function hexToRgba(hex, alpha) {
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  return 'rgba(' + r + ',' + g + ',' + b + ',' + alpha + ')';
}

function makeNode(overrides) {
  return {
    id: overrides.id || 'node-' + Date.now() + '-' + Math.random().toString(36).slice(2, 6),
    label: overrides.label || 'untitled',
    description: overrides.description || '',
    status: overrides.status || 'pending',
    agent: overrides.agent || null,
    agentColor: overrides.agentColor || null,
    x: overrides.x || null,
    y: overrides.y || null,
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

function findRoot(node, edges, nodes) {
  const visited = new Set();
  let current = node;
  while (current && !current.root) {
    visited.add(current.id);
    const parentEdge = edges.find(function(e) {
      return (e.target.id || e.target) === current.id && !visited.has(e.source.id || e.source);
    });
    if (!parentEdge) break;
    const parentId = parentEdge.source.id || parentEdge.source;
    current = nodes.find(function(n) { return n.id === parentId; });
    if (!current) break;
  }
  return current ? current.id : node.id;
}

// --- Edge bezier helpers ---

function edgeControlPoint(source, target) {
  const mx = (source.x + target.x) / 2;
  const my = (source.y + target.y) / 2;
  const dx = target.x - source.x;
  const dy = target.y - source.y;
  const len = Math.sqrt(dx * dx + dy * dy) || 1;
  const offset = len * 0.15;
  const px = -dy / len * offset;
  const py = dx / len * offset;
  return { x: mx + px, y: my + py };
}

function quadBezierAt(t, x0, y0, cx, cy, x1, y1) {
  const mt = 1 - t;
  return {
    x: mt * mt * x0 + 2 * mt * t * cx + t * t * x1,
    y: mt * mt * y0 + 2 * mt * t * cy + t * t * y1,
  };
}


// ============================================================
// BrainSimulation
// ============================================================

const BrainSimulation = (function() {
  'use strict';

  function clusterForce(strength, stateRef) {
    let nodes;
    function force(alpha) {
      const clusters = new Map();
      for (const node of nodes) {
        const rootId = findRoot(node, stateRef.edges, stateRef.nodes);
        if (!clusters.has(rootId)) clusters.set(rootId, []);
        clusters.get(rootId).push(node);
      }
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

  function init(state) {
    const cw = state.canvas ? state.canvas.width : window.innerWidth;
    const ch = state.canvas ? state.canvas.height : window.innerHeight;

    state.simulation = d3.forceSimulation(state.nodes)
      .force('charge', d3.forceManyBody()
        .strength(function(d) { return d.root ? -400 : -150; })
        .distanceMin(20)
        .distanceMax(500)
      )
      .force('link', d3.forceLink(state.edges)
        .id(function(d) { return d.id; })
        .distance(function(d) { return d.strength > 0.7 ? 80 : 140; })
        .strength(function(d) { return (d.strength || 0.5) * 0.8; })
      )
      .force('center', d3.forceCenter(cw / 2, ch / 2).strength(0.03))
      .force('collision', d3.forceCollide()
        .radius(function(d) { return (d.radius || 12) + 8; })
        .strength(0.7)
        .iterations(2)
      )
      .force('cluster', clusterForce(0.15, state))
      .velocityDecay(0.35)
      .alphaDecay(0.008)
      .alphaMin(0.005)
      .on('tick', null);

    // Manual stepping only — the render loop calls simulation.tick()
    state.simulation.stop();
  }

  function addNode(state, node) {
    // Set initial position at canvas center with jitter
    const cw = state.canvas ? state.canvas.width : window.innerWidth;
    const ch = state.canvas ? state.canvas.height : window.innerHeight;
    if (node.x == null) node.x = cw / 2 + (Math.random() - 0.5) * 60;
    if (node.y == null) node.y = ch / 2 + (Math.random() - 0.5) * 60;

    state.nodes.push(node);

    if (state.simulation) {
      state.simulation.nodes(state.nodes);
      reheat(state);
    }
  }

  function removeNode(state, nodeId) {
    const idx = state.nodes.findIndex(function(n) { return n.id === nodeId; });
    if (idx === -1) return;
    state.nodes.splice(idx, 1);

    // Remove connected edges
    state.edges = state.edges.filter(function(e) {
      const sid = e.source.id || e.source;
      const tid = e.target.id || e.target;
      return sid !== nodeId && tid !== nodeId;
    });

    // Clear agent assignments
    for (const agent of state.agents) {
      if (agent.currentNodeId === nodeId) agent.currentNodeId = null;
    }

    if (state.simulation) {
      state.simulation.nodes(state.nodes);
      state.simulation.force('link').links(state.edges);
      reheat(state);
    }
  }

  function addEdge(state, edge) {
    if (!edge.particles) edge.particles = [];
    state.edges.push(edge);
    if (state.simulation) {
      state.simulation.force('link').links(state.edges);
      reheat(state);
    }
  }

  function removeEdge(state, sourceId, targetId) {
    state.edges = state.edges.filter(function(e) {
      const sid = e.source.id || e.source;
      const tid = e.target.id || e.target;
      return !(sid === sourceId && tid === targetId);
    });
    if (state.simulation) {
      state.simulation.force('link').links(state.edges);
      reheat(state);
    }
  }

  function reheat(state) {
    if (state.simulation) {
      state.simulation.alpha(0.3).restart();
      state.simulation.stop(); // we tick manually
    }
  }

  return {
    init: init,
    addNode: addNode,
    removeNode: removeNode,
    addEdge: addEdge,
    removeEdge: removeEdge,
    reheat: reheat,
  };
})();


// ============================================================
// BrainRenderer
// ============================================================

const BrainRenderer = (function() {
  'use strict';

  // --- Noise ---
  let noiseImageData = null;

  function initNoise(ctx) {
    noiseImageData = ctx.createImageData(128, 128);
    const d = noiseImageData.data;
    for (let i = 0; i < d.length; i += 4) {
      const v = Math.random() * 255;
      d[i] = v;
      d[i + 1] = v;
      d[i + 2] = v;
      d[i + 3] = Math.random() * 8;
    }
  }

  function drawNoise(ctx, w, h, time) {
    if (!noiseImageData) return;
    const ox = Math.floor((time / 200) % 128);
    const oy = Math.floor((time / 300) % 128);
    for (let x = -128; x < w + 128; x += 128) {
      for (let y = -128; y < h + 128; y += 128) {
        ctx.putImageData(noiseImageData, x + ox, y + oy);
      }
    }
  }

  // --- Node rendering ---

  function drawNode(ctx, node, state) {
    const color = STATUS_COLORS[node.status] || STATUS_COLORS.pending;

    // Breathing oscillation
    const breathPeriod = node.root ? 3000 : 4000;
    const breathAmp = 2;
    const breath = Math.sin((state.now + node.pulsePhase) / breathPeriod * Math.PI * 2) * breathAmp;
    const r = node.radius + breath;

    // Outer glow: 3 concentric layers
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
      const fireProgress = 1 - (node.fireUntil - state.now) / 600;
      if (fireProgress >= 0 && fireProgress <= 1) {
        const burstRadius = r + fireProgress * 40;
        const burstAlpha = (1 - fireProgress) * 0.5;
        ctx.beginPath();
        ctx.arc(node.x, node.y, burstRadius, 0, Math.PI * 2);
        ctx.strokeStyle = hexToRgba(color, burstAlpha);
        ctx.lineWidth = 2;
        ctx.stroke();
      }
    }

    // Blocked pulse (faster throb)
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

    // Inner highlight (subtle 3D)
    ctx.beginPath();
    ctx.arc(node.x - r * 0.25, node.y - r * 0.25, r * 0.5, 0, Math.PI * 2);
    ctx.fillStyle = hexToRgba('#ffffff', 0.08);
    ctx.fill();

    // Label (only if zoomed in or hovered/selected)
    const effectiveScale = state.transform ? state.transform.k : 1;
    if (effectiveScale > 0.6 || node === state.hoveredNode || node === state.selectedNode) {
      ctx.font = Math.max(10, 12 / effectiveScale) + "px 'IBM Plex Mono', monospace";
      ctx.fillStyle = '#c8d6e5';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'top';
      ctx.fillText(node.label, node.x, node.y + r + 6);
    }
  }

  // --- Edge rendering ---

  function drawEdge(ctx, edge, state) {
    const source = edge.source;
    const target = edge.target;
    if (!source.x || !target.x) return;

    const cp = edgeControlPoint(source, target);

    const hasParticles = edge.particles && edge.particles.length > 0;
    const baseAlpha = hasParticles ? 0.35 : 0.1 + (edge.strength || 0.5) * 0.1;
    const color = hasParticles
      ? 'rgba(255, 149, 0, ' + baseAlpha + ')'
      : 'rgba(0, 212, 255, ' + baseAlpha + ')';

    ctx.beginPath();
    ctx.moveTo(source.x, source.y);
    ctx.quadraticCurveTo(cp.x, cp.y, target.x, target.y);
    ctx.strokeStyle = color;
    ctx.lineWidth = hasParticles ? 1.5 : 0.8;
    ctx.stroke();
  }

  // --- Edge particles ---

  function updateAndDrawParticles(ctx, edge, state) {
    const source = edge.source;
    const target = edge.target;
    if (!source.x || !target.x) return;
    if (!edge.particles || edge.particles.length === 0) return;

    const cp = edgeControlPoint(source, target);

    for (let i = edge.particles.length - 1; i >= 0; i--) {
      const p = edge.particles[i];

      // Advance
      p.t += (p.speed || 0.8) * (state.deltaTime / 1000);

      if (p.t >= 1.0) {
        // Arrived: trigger firing burst on target
        target.fireUntil = state.now + 600;
        edge.particles.splice(i, 1);
        continue;
      }

      const pos = quadBezierAt(p.t, source.x, source.y, cp.x, cp.y, target.x, target.y);

      // Particle dot
      ctx.beginPath();
      ctx.arc(pos.x, pos.y, 3, 0, Math.PI * 2);
      ctx.fillStyle = p.color || '#ff9500';
      ctx.fill();

      // Glow
      ctx.beginPath();
      ctx.arc(pos.x, pos.y, 8, 0, Math.PI * 2);
      ctx.fillStyle = hexToRgba(p.color || '#ff9500', 0.15);
      ctx.fill();
    }
  }

  // --- Agent indicator ---

  function drawAgentIndicator(ctx, agent, state) {
    if (!agent.currentNodeId) return;
    const node = state.nodes.find(function(n) { return n.id === agent.currentNodeId; });
    if (!node || node.x == null) return;

    const r = node.radius + 6;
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

  // --- Hit testing ---

  function screenToWorld(state, sx, sy) {
    const t = state.transform;
    return [
      (sx - t.x) / t.k,
      (sy - t.y) / t.k,
    ];
  }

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

  // --- Zoom ---

  function initZoom(state) {
    const zoom = d3.zoom()
      .scaleExtent([0.2, 5])
      .on('zoom', function(event) {
        state.transform = event.transform;
      });

    d3.select(state.canvas).call(zoom);
    state._zoomBehavior = zoom;
  }

  // --- Drag ---

  function initDrag(state) {
    d3.select(state.canvas).on('mousedown.drag', function(event) {
      const rect = state.canvas.getBoundingClientRect();
      const sx = event.clientX - rect.left;
      const sy = event.clientY - rect.top;
      const wp = screenToWorld(state, sx, sy);
      const node = findNodeAtPoint(state, wp[0], wp[1]);
      if (!node) return;

      event.stopPropagation();
      state.draggingNode = node;
      node.fx = node.x;
      node.fy = node.y;
      if (state.simulation) state.simulation.alphaTarget(0.1).restart();

      function onMove(e) {
        const r2 = state.canvas.getBoundingClientRect();
        const s2 = screenToWorld(state, e.clientX - r2.left, e.clientY - r2.top);
        node.fx = s2[0];
        node.fy = s2[1];
      }

      function onUp() {
        node.fx = null;
        node.fy = null;
        state.draggingNode = null;
        if (state.simulation) {
          state.simulation.alphaTarget(0);
          BrainSimulation.reheat(state);
        }
        window.removeEventListener('mousemove', onMove);
        window.removeEventListener('mouseup', onUp);
      }

      window.addEventListener('mousemove', onMove);
      window.addEventListener('mouseup', onUp);
    });
  }

  // --- Mouse events ---

  function initMouseEvents(state) {
    state.canvas.addEventListener('mousemove', function(e) {
      const rect = state.canvas.getBoundingClientRect();
      state.mouseX = e.clientX - rect.left;
      state.mouseY = e.clientY - rect.top;
      const wp = screenToWorld(state, state.mouseX, state.mouseY);
      state.hoveredNode = findNodeAtPoint(state, wp[0], wp[1]);
      state.canvas.style.cursor = state.hoveredNode ? 'pointer' : 'default';
    });

    state.canvas.addEventListener('click', function(e) {
      const rect = state.canvas.getBoundingClientRect();
      const wp = screenToWorld(state, e.clientX - rect.left, e.clientY - rect.top);
      const node = findNodeAtPoint(state, wp[0], wp[1]);
      if (node) {
        state.selectedNode = node;
        if (typeof BrainUI !== 'undefined') BrainUI.showDrawer(state, node);
      } else if (state.drawerOpen) {
        state.selectedNode = null;
        if (typeof BrainUI !== 'undefined') BrainUI.hideDrawer(state);
      }
    });
  }

  // --- Resize ---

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

  // --- Main render loop ---

  function loop(timestamp) {
    state.deltaTime = timestamp - state.lastFrameTime;
    state.lastFrameTime = timestamp;
    state.now = timestamp;

    // Step physics
    if (state.simulation) state.simulation.tick();

    const ctx = state.ctx;
    const w = state.canvas.width;
    const h = state.canvas.height;

    // Clear
    ctx.save();
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.fillStyle = '#0a0e1a';
    ctx.fillRect(0, 0, w, h);

    // Background noise
    drawNoise(ctx, w, h, state.now);

    // Apply zoom/pan transform
    ctx.setTransform(
      state.transform.k, 0, 0, state.transform.k,
      state.transform.x, state.transform.y
    );

    // Edges
    for (const edge of state.edges) {
      drawEdge(ctx, edge, state);
    }

    // Edge particles
    for (const edge of state.edges) {
      updateAndDrawParticles(ctx, edge, state);
    }

    // Nodes
    for (const node of state.nodes) {
      if (node.x == null || node.y == null) continue;
      drawNode(ctx, node, state);
    }

    // Agent indicators
    for (const agent of state.agents) {
      drawAgentIndicator(ctx, agent, state);
    }

    ctx.restore();

    // UI overlays (HTML-based, handled by BrainUI if available)
    if (typeof BrainUI !== 'undefined' && BrainUI.updateOverlays) {
      BrainUI.updateOverlays(state);
    }

    requestAnimationFrame(loop);
  }

  // We capture the state reference in init for the loop closure
  let state;

  function init(stateRef) {
    state = stateRef;

    // Canvas setup
    state.canvas = document.getElementById('brain');
    if (!state.canvas) {
      state.canvas = document.createElement('canvas');
      state.canvas.id = 'brain';
      document.body.appendChild(state.canvas);
    }
    state.ctx = state.canvas.getContext('2d');
    state.canvas.width = window.innerWidth;
    state.canvas.height = window.innerHeight;
    state.transform = d3.zoomIdentity;
    state.lastFrameTime = 0;
    state.deltaTime = 0;
    state.now = 0;

    // Init noise
    initNoise(state.ctx);

    // Zoom + pan
    initZoom(state);

    // Drag
    initDrag(state);

    // Mouse hover + click
    initMouseEvents(state);

    // Resize handler
    window.addEventListener('resize', function() { resize(state); });

    // Start render loop
    requestAnimationFrame(loop);
  }

  return {
    init: init,
    resize: resize,
    screenToWorld: screenToWorld,
    findNodeAtPoint: findNodeAtPoint,
    STATUS_COLORS: STATUS_COLORS,
  };
})();
