/* ============================================================
   WorkCenter Brain Interface — UI Interaction Layer (BrainUI)

   HTML/CSS overlay elements positioned on top of <canvas id="brain">.
   Updated each frame by BrainUI.updateOverlays(state) called from
   BrainRenderer's rAF loop.

   Reads from shared state object:
     state.nodes[], state.edges[], state.agents[],
     state.hoveredNode, state.selectedNode, state.drawerOpen,
     state.mouseX, state.mouseY, state.wsConnected,
     state._heartbeatValue, state.activityLog[]

   Status colors match BrainRenderer:
     objective: #00d4ff, active: #ff9500, completed: #00ff88,
     blocked: #ff3366, pending: #445566
   ============================================================ */

const STATUS_COLORS = {
  objective: '#00d4ff',
  active:    '#ff9500',
  completed: '#00ff88',
  blocked:   '#ff3366',
  pending:   '#445566',
};

// ============================================================
//  DOM references (cached on init)
// ============================================================

let hudAgentsEl, hudTasksEl, hudObjectiveEl, hbCanvas, hbCtx;
let inputEl;
let tooltipEl;
let drawerEl, drawerContentEl, drawerCloseEl;
let feedEl;
let wsDotEl, wsLabelEl;

let heartbeatInterval = null;

// ============================================================
//  BrainUI module
// ============================================================

const BrainUI = {

  init(state) {
    // Cache DOM refs
    hudAgentsEl   = document.getElementById('hud-agents');
    hudTasksEl    = document.getElementById('hud-tasks');
    hudObjectiveEl = document.getElementById('hud-objective');
    hbCanvas      = document.getElementById('hud-heartbeat');
    if (hbCanvas) hbCtx = hbCanvas.getContext('2d');

    inputEl       = document.getElementById('objective-input');
    tooltipEl     = document.getElementById('tooltip');
    drawerEl      = document.getElementById('drawer');
    drawerContentEl = document.getElementById('drawer-content');
    drawerCloseEl = document.getElementById('drawer-close');
    feedEl        = document.getElementById('activity-feed');
    wsDotEl       = document.getElementById('ws-dot');
    wsLabelEl     = document.getElementById('ws-label');

    // Input bar: submit on Enter
    if (inputEl) {
      inputEl.addEventListener('keydown', function(e) {
        if (e.key === 'Enter' && inputEl.value.trim()) {
          var text = inputEl.value.trim();
          inputEl.value = '';
          inputEl.blur();
          // BrainAPI.decompose is called by the integration layer
          // Dispatch a custom event for the API module to pick up
          window.dispatchEvent(new CustomEvent('objective-submit', { detail: text }));
        }
      });

      inputEl.addEventListener('focus', function() { state.inputFocused = true; });
      inputEl.addEventListener('blur', function() { state.inputFocused = false; });
    }

    // Drawer close button
    if (drawerCloseEl) {
      drawerCloseEl.addEventListener('click', function() {
        BrainUI.hideDrawer(state);
      });
    }

    // Start heartbeat ECG on a 50ms interval
    if (hbCtx) {
      hbCtx.fillStyle = '#0a0e1a';
      hbCtx.fillRect(0, 0, 120, 24);
      heartbeatInterval = setInterval(function() {
        updateHeartbeat(hbCtx, state);
      }, 50);
    }
  },

  // Called every frame by BrainRenderer
  updateOverlays(state) {
    updateTooltipOverlay(state);
    updateHUDOverlay(state);
    updateWSStatus(state);
  },

  showDrawer(state, node) {
    if (!node || !drawerEl || !drawerContentEl) return;

    state.selectedNode = node;
    state.drawerOpen = true;

    var color = STATUS_COLORS[node.status] || STATUS_COLORS.pending;
    var agentColor = '#8899aa';
    if (node.agent) {
      var ag = state.agents.find(function(a) { return a.id === node.agent; });
      if (ag) agentColor = ag.color || '#ff9500';
    }

    var html = '';
    html += '<div class="drawer-label" style="color:' + color + '">' + esc(node.label) + '</div>';
    html += '<div class="drawer-status">STATUS: <span style="color:' + color + '">' + esc(node.status) + '</span></div>';
    if (node.agent) {
      html += '<div class="drawer-agent">AGENT: <span style="color:' + agentColor + '">' + esc(node.agent) + '</span></div>';
    }
    html += '<hr class="drawer-divider">';

    if (node.description) {
      html += '<div class="drawer-description">' + esc(node.description) + '</div>';
      html += '<hr class="drawer-divider">';
    }

    // Blocks
    if (node.blocks && node.blocks.length > 0) {
      var blocksLinks = node.blocks.map(function(bid) {
        var bn = state.nodes.find(function(n) { return n.id === bid; });
        var label = bn ? bn.label : bid;
        return '<span class="drawer-dep-link" data-node-id="' + esc(bid) + '">' + esc(label) + '</span>';
      }).join(', ');
      html += '<div class="drawer-deps">BLOCKS: ' + blocksLinks + '</div>';
    }

    // Blocked by
    if (node.blockedBy && node.blockedBy.length > 0) {
      var bbLinks = node.blockedBy.map(function(bid) {
        var bn = state.nodes.find(function(n) { return n.id === bid; });
        var label = bn ? bn.label : bid;
        return '<span class="drawer-dep-link" data-node-id="' + esc(bid) + '">' + esc(label) + '</span>';
      }).join(', ');
      html += '<div class="drawer-deps">BLOCKED BY: ' + bbLinks + '</div>';
    }

    drawerContentEl.innerHTML = html;

    // Make dependency links clickable
    var depLinks = drawerContentEl.querySelectorAll('.drawer-dep-link');
    for (var i = 0; i < depLinks.length; i++) {
      depLinks[i].addEventListener('click', function(e) {
        var nodeId = e.target.getAttribute('data-node-id');
        var targetNode = state.nodes.find(function(n) { return n.id === nodeId; });
        if (targetNode) BrainUI.showDrawer(state, targetNode);
      });
    }

    drawerEl.classList.add('open');
  },

  hideDrawer(state) {
    if (!drawerEl) return;
    state.selectedNode = null;
    state.drawerOpen = false;
    drawerEl.classList.remove('open');
  },

  addActivity(state, text, color) {
    if (!feedEl) return;

    // Timestamp
    var now = new Date();
    var ts = pad2(now.getHours()) + ':' + pad2(now.getMinutes()) + ':' + pad2(now.getSeconds());

    // Track in state
    if (!state.activityLog) state.activityLog = [];
    state.activityLog.push({ text: text, timestamp: ts, color: color || '#8899aa' });
    if (state.activityLog.length > 50) state.activityLog.shift();

    // Create DOM entry (prepend = newest on top)
    var el = document.createElement('div');
    el.className = 'feed-entry';
    el.innerHTML = '<span class="timestamp">' + ts + '</span>'
      + '<span class="highlight" style="color:' + (color || '#c8d6e5') + '">'
      + esc(text) + '</span>';

    if (feedEl.firstChild) {
      feedEl.insertBefore(el, feedEl.firstChild);
    } else {
      feedEl.appendChild(el);
    }

    // Trim excess DOM entries
    while (feedEl.children.length > 50) {
      feedEl.removeChild(feedEl.lastChild);
    }
  },
};

// ============================================================
//  Tooltip — reads state.hoveredNode, state.mouseX, state.mouseY
// ============================================================

function updateTooltipOverlay(state) {
  if (!tooltipEl) return;

  if (state.hoveredNode) {
    var node = state.hoveredNode;
    var color = STATUS_COLORS[node.status] || STATUS_COLORS.pending;
    tooltipEl.style.display = 'block';
    tooltipEl.style.left = (state.mouseX + 14) + 'px';
    tooltipEl.style.top = (state.mouseY - 8) + 'px';
    tooltipEl.innerHTML = '<span style="color:' + color + '">' + esc(node.label) + '</span>'
      + (node.agent ? '<br><span style="color:#8899aa">' + esc(node.agent) + '</span>' : '');
  } else {
    tooltipEl.style.display = 'none';
  }
}

// ============================================================
//  HUD — agent counts, task counts, objective, heartbeat
// ============================================================

function updateHUDOverlay(state) {
  if (!hudAgentsEl || !hudTasksEl) return;

  var agents = state.agents || [];
  var working = 0, idle = 0;
  for (var i = 0; i < agents.length; i++) {
    if (agents[i].status === 'working') working++;
    else if (agents[i].status === 'idle') idle++;
  }
  hudAgentsEl.innerHTML = 'AGENTS <span class="hud-count-active">' + working + ' active</span>'
    + ' / <span class="hud-count-idle">' + idle + ' idle</span>';

  var nodes = state.nodes || [];
  var total = 0, active = 0, done = 0, blocked = 0;
  for (var i = 0; i < nodes.length; i++) {
    if (nodes[i].root) continue; // don't count root/objective nodes as tasks
    total++;
    var s = nodes[i].status;
    if (s === 'active') active++;
    else if (s === 'completed') done++;
    else if (s === 'blocked') blocked++;
  }
  hudTasksEl.innerHTML = 'TASKS <span>' + total + ' total</span>'
    + ' / <span class="hud-count-active">' + active + ' active</span>'
    + ' / <span class="hud-count-done">' + done + ' done</span>'
    + ' / <span class="hud-count-blocked">' + blocked + ' blocked</span>';

  // Objective: first root node label
  if (hudObjectiveEl) {
    var obj = '--';
    for (var i = 0; i < nodes.length; i++) {
      if (nodes[i].root) { obj = nodes[i].label; break; }
    }
    hudObjectiveEl.textContent = obj;
  }
}

// ============================================================
//  Heartbeat ECG — 120x24 canvas, scrolling left
// ============================================================

function updateHeartbeat(ctx, state) {
  // Shift existing pixels left by 1
  var imageData = ctx.getImageData(1, 0, 119, 24);
  ctx.fillStyle = '#0a0e1a';
  ctx.fillRect(0, 0, 120, 24);
  ctx.putImageData(imageData, 0, 0);

  // Draw new column at x=119
  var v = state._heartbeatValue || 0;
  var y = 12 - v * 10;

  ctx.fillStyle = '#00d4ff';
  ctx.fillRect(119, Math.min(y, 12), 1, Math.abs(y - 12) + 1);

  // Baseline
  ctx.fillStyle = 'rgba(0, 212, 255, 0.2)';
  ctx.fillRect(119, 12, 1, 1);

  // Decay
  state._heartbeatValue = (state._heartbeatValue || 0) * 0.85;
}

// ============================================================
//  WebSocket connection status indicator
// ============================================================

function updateWSStatus(state) {
  if (!wsDotEl || !wsLabelEl) return;

  if (state.wsConnected) {
    wsDotEl.className = 'connected';
    wsLabelEl.textContent = 'connected';
  } else {
    wsDotEl.className = 'disconnected';
    wsLabelEl.textContent = 'disconnected';
  }
}

// ============================================================
//  Helpers
// ============================================================

function esc(str) {
  if (!str) return '';
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function pad2(n) {
  return n < 10 ? '0' + n : '' + n;
}

// Export
window.BrainUI = BrainUI;
