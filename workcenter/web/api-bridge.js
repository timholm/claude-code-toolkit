// api-bridge.js — BrainData + BrainAPI modules
// WorkCenter brain data nervous system.
// Connects the visual brain to REST API, WebSocket, and Anthropic (via backend proxy).
//
// Depends on (provided by other modules in index.html):
//   - state (shared state object, Section 2)
//   - BrainSimulation.addNode, removeNode, addEdge, removeEdge, reheat
//   - BrainUI.addActivity
//   - makeNode, mapTaskStatus, radiusForStatus, hexToRgba (helpers, Section 8)
//   - STATUS_COLORS (Section 4.3)

// ---------------------------------------------------------------------------
// STATUS_COLORS — duplicated here for standalone reference; authoritative
// copy lives in the renderer module. Integration will merge.
// ---------------------------------------------------------------------------

var STATUS_COLORS = {
  objective: '#00d4ff',
  active:    '#ff9500',
  completed: '#00ff88',
  blocked:   '#ff3366',
  pending:   '#445566',
};

// ---------------------------------------------------------------------------
// Helper functions (Section 8)
// ---------------------------------------------------------------------------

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

function mapTaskStatus(backendStatus, owner) {
  if (backendStatus === 'completed') return 'completed';
  if (backendStatus === 'blocked') return 'blocked';
  if (backendStatus === 'in_progress' && owner) return 'active';
  if (backendStatus === 'in_progress') return 'active';
  return 'pending';
}

function radiusForStatus(status) {
  switch (status) {
    case 'objective': return 24;
    case 'in_progress': return 16;
    case 'active': return 16;
    case 'completed': return 14;
    case 'blocked': return 14;
    default: return 12;
  }
}

function hexToRgba(hex, alpha) {
  var r = parseInt(hex.slice(1, 3), 16);
  var g = parseInt(hex.slice(3, 5), 16);
  var b = parseInt(hex.slice(5, 7), 16);
  return 'rgba(' + r + ',' + g + ',' + b + ',' + alpha + ')';
}

function findRoot(node, edges, nodes) {
  var visited = new Set();
  var current = node;
  while (current && !current.root) {
    visited.add(current.id);
    var parentEdge = edges.find(function (e) {
      return (e.target.id || e.target) === current.id && !visited.has(e.source.id || e.source);
    });
    if (!parentEdge) break;
    var parentId = parentEdge.source.id || parentEdge.source;
    current = nodes.find(function (n) { return n.id === parentId; });
    if (!current) break;
  }
  return current ? current.id : node.id;
}

// ---------------------------------------------------------------------------
// BrainData — Section 6
// ---------------------------------------------------------------------------

var BrainData = {

  init: function (state) {
    this.seedFromAPI(state).then(function (ok) {
      if (!ok) {
        state.demoMode = true;
        BrainData.seedDemoData(state);
      }
    });
    this.connectWebSocket(state);
  },

  // 6.2 — Seed from REST API
  seedFromAPI: async function (state) {
    try {
      var res = await fetch('/api/v1/teams');
      if (!res.ok) throw new Error(res.status);
      var data = await res.json();
      var teams = data.teams || [];

      if (teams.length === 0) return true; // Empty state, not an error

      for (var i = 0; i < teams.length; i++) {
        var team = teams[i];

        // Root node per team
        var rootNode = makeNode({
          id: 'team:' + team.name,
          label: team.name,
          description: team.description || '',
          status: 'objective',
          root: true,
          radius: 24,
        });
        BrainSimulation.addNode(state, rootNode);

        // Fetch tasks
        var taskRes = await fetch('/api/v1/teams/' + encodeURIComponent(team.name) + '/tasks');
        if (taskRes.ok) {
          var taskData = await taskRes.json();
          var tasks = taskData.tasks || [];

          // First pass: create all task nodes
          for (var j = 0; j < tasks.length; j++) {
            var task = tasks[j];
            var taskNode = makeNode({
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
          }

          // Second pass: create edges (all nodes exist now)
          for (var j2 = 0; j2 < tasks.length; j2++) {
            var task2 = tasks[j2];
            var hasParent = false;

            var deps = task2.blockedBy || [];
            for (var k = 0; k < deps.length; k++) {
              var depNode = state.nodes.find(function(n) { return n.id === deps[k]; });
              if (depNode) {
                BrainSimulation.addEdge(state, {
                  source: deps[k],
                  target: task2.id,
                  strength: 0.7,
                  particles: [],
                });
                hasParent = true;
              }
            }

            // Tasks with no valid blockedBy are direct children of the root
            if (!hasParent) {
              BrainSimulation.addEdge(state, {
                source: rootNode.id,
                target: task2.id,
                strength: 0.5,
                particles: [],
              });
            }
          }
        }

        // Register agents from team.members
        var members = team.members || [];
        for (var m = 0; m < members.length; m++) {
          var member = members[m];
          var assignedNode = state.nodes.find(function(n) {
            return n.agent === member.name;
          });
          state.agents.push({
            id: member.name,
            color: member.color || '#ff9500',
            status: member.state || 'idle',
            currentNodeId: assignedNode ? assignedNode.id : null,
          });
        }
      }
      return true;
    } catch (e) {
      console.warn('No backend available:', e.message);
      return false;
    }
  },

  // 6.3 — WebSocket connection with exponential backoff
  connectWebSocket: function (state) {
    var protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    var url = protocol + '//' + location.host + '/ws';

    try {
      state.ws = new WebSocket(url);
    } catch (e) {
      console.warn('WebSocket creation failed:', e.message);
      return;
    }

    state.ws.onopen = function () {
      state.wsConnected = true;
      state.wsReconnectDelay = 1000;
      BrainUI.addActivity(state, 'connected to backend', '#00ff88');
    };

    state.ws.onclose = function () {
      state.wsConnected = false;
      BrainUI.addActivity(state, 'disconnected from backend', '#ff3366');
      // Reconnect with exponential backoff
      setTimeout(function () { BrainData.connectWebSocket(state); }, state.wsReconnectDelay);
      state.wsReconnectDelay = Math.min(state.wsReconnectDelay * 2, 30000);
    };

    state.ws.onmessage = function (event) {
      state._heartbeatValue = 1.0; // spike the heartbeat waveform
      try {
        var data = JSON.parse(event.data);
        if (data.type === 'pong') return;
        if (data.type === 'ping') {
          state.ws.send(JSON.stringify({ type: 'pong' }));
          return;
        }
        BrainData.handleEvent(state, data);
      } catch (e) {
        console.warn('WS parse error:', e);
      }
    };
  },

  // 6.4 — Event handling
  handleEvent: function (state, event) {
    switch (event.type) {

      case 'team_update':
      case 'team_created':
      case 'team_updated': {
        var teamId = 'team:' + event.team;
        var rootNode = state.nodes.find(function (n) { return n.id === teamId; });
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
          for (var i = 0; i < event.payload.members.length; i++) {
            var member = event.payload.members[i];
            var agent = state.agents.find(function (a) { return a.id === member.name; });
            if (!agent) {
              agent = { id: member.name, color: member.color || '#ff9500', status: 'idle', currentNodeId: null };
              state.agents.push(agent);
            }
            agent.color = member.color || agent.color;
          }
        }
        BrainUI.addActivity(state, 'team "' + event.team + '" updated', '#00d4ff');
        break;
      }

      case 'team_deleted': {
        // Remove all nodes belonging to this team
        var teamPrefix = 'team:' + event.team;
        var toRemove = state.nodes.filter(function (n) {
          return n.id === teamPrefix || n.id.startsWith(teamPrefix + ':');
        });
        for (var i = 0; i < toRemove.length; i++) {
          BrainSimulation.removeNode(state, toRemove[i].id);
        }
        BrainUI.addActivity(state, 'team "' + event.team + '" deleted', '#445566');
        break;
      }

      case 'task_update':
      case 'task_created':
      case 'task_updated': {
        var taskId = event.taskId || (event.payload && event.payload.id);
        if (!taskId) break;
        var node = state.nodes.find(function (n) { return n.id === taskId; });
        var payload = event.payload || {};
        var status = mapTaskStatus(payload.status, payload.owner);

        if (!node) {
          // New task — create node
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
          var teamNodeId = 'team:' + event.team;
          if (state.nodes.find(function (n) { return n.id === teamNodeId; })) {
            BrainSimulation.addEdge(state, {
              source: teamNodeId, target: taskId, strength: 0.5, particles: [],
            });
          }

          // Dependency edges
          var deps = payload.blockedBy || [];
          for (var i = 0; i < deps.length; i++) {
            BrainSimulation.addEdge(state, {
              source: deps[i], target: taskId, strength: 0.7, particles: [],
            });
          }

          BrainUI.addActivity(state, 'task "' + (payload.subject || taskId) + '" created', '#00d4ff');
        } else {
          // Existing task — update
          var oldStatus = node.status;
          node.status = status;
          node.label = payload.subject || node.label;
          node.description = payload.description || node.description;
          node.agent = payload.owner || node.agent;
          node.radius = radiusForStatus(payload.status);
          node.blockedBy = payload.blockedBy || node.blockedBy;
          node.blocks = payload.blocks || node.blocks;

          // Status change triggers firing animation
          if (oldStatus !== node.status) {
            node.fireUntil = (state.now || performance.now()) + 600;
          }

          // Update agent assignment
          if (payload.owner) {
            var agent = state.agents.find(function (a) { return a.id === payload.owner; });
            if (agent) agent.currentNodeId = taskId;
          }

          BrainUI.addActivity(state,
            'task "' + node.label + '" -> ' + payload.status,
            STATUS_COLORS[node.status]
          );
        }
        break;
      }

      case 'task_deleted': {
        var taskId = event.taskId || (event.payload && event.payload.id);
        if (taskId) {
          BrainSimulation.removeNode(state, taskId);
          BrainUI.addActivity(state, 'task ' + taskId + ' removed', '#445566');
        }
        break;
      }

      case 'agent_status': {
        var agentName = event.agent || (event.payload && event.payload.name);
        if (!agentName) break;
        var agent = state.agents.find(function (a) { return a.id === agentName; });
        if (!agent) {
          agent = { id: agentName, color: '#ff9500', status: 'idle', currentNodeId: null };
          state.agents.push(agent);
        }
        var newStatus = event.payload.status === 'running' ? 'working' : (event.payload.status || 'idle');
        agent.status = newStatus;

        // Firing animation on the agent's current node
        if (agent.currentNodeId) {
          var node = state.nodes.find(function (n) { return n.id === agent.currentNodeId; });
          if (node) node.fireUntil = (state.now || performance.now()) + 600;
        }

        BrainUI.addActivity(state, agentName + ' -> ' + agent.status, agent.color);
        break;
      }

      case 'agent_joined': {
        var agentName = event.agent || (event.payload && event.payload.name);
        if (!agentName) break;
        var existing = state.agents.find(function (a) { return a.id === agentName; });
        if (!existing) {
          state.agents.push({
            id: agentName,
            color: (event.payload && event.payload.color) || '#ff9500',
            status: 'idle',
            currentNodeId: null,
          });
        }
        BrainUI.addActivity(state, agentName + ' joined ' + event.team, '#00d4ff');
        break;
      }

      case 'agent_left': {
        var agentName = event.agent || (event.payload && event.payload.name);
        state.agents = state.agents.filter(function (a) { return a.id !== agentName; });
        BrainUI.addActivity(state, agentName + ' left ' + event.team, '#445566');
        break;
      }

      case 'message': {
        var from = event.payload && event.payload.from;
        var to = event.payload && event.payload.to;
        if (!from || !to) break;

        // Find source and target nodes via agent's current node
        var fromAgent = state.agents.find(function (a) { return a.id === from; });
        var toAgent = state.agents.find(function (a) { return a.id === to; });
        var fromNodeId = fromAgent && fromAgent.currentNodeId;
        var toNodeId = toAgent && toAgent.currentNodeId;

        if (fromNodeId && toNodeId && fromNodeId !== toNodeId) {
          // Find or create a temporary edge and send a particle
          var edge = state.edges.find(function (e) {
            return (e.source.id || e.source) === fromNodeId && (e.target.id || e.target) === toNodeId;
          });
          if (!edge) {
            edge = { source: fromNodeId, target: toNodeId, strength: 0.3, particles: [] };
            BrainSimulation.addEdge(state, edge);
          }
          edge.particles.push({ t: 0, speed: 0.8, color: (fromAgent && fromAgent.color) || '#ff9500' });
        }

        BrainUI.addActivity(state, from + ' -> ' + to + ': message', '#c8d6e5');
        break;
      }

      default:
        console.log('Unknown event type:', event.type);
    }
  },

  // 6.5 — Demo mode
  seedDemoData: function (state) {
    BrainUI.addActivity(state, 'demo mode — no backend detected', '#ff9500');

    // Root objective
    var root = makeNode({
      id: 'objective-1',
      label: 'Build dashboard',
      status: 'objective',
      root: true,
      radius: 24,
    });
    BrainSimulation.addNode(state, root);

    // 15 task nodes with varied statuses
    var demoTasks = [
      { id: 't1',  label: 'Design API schema',   status: 'completed', agent: 'architect' },
      { id: 't2',  label: 'Set up database',      status: 'completed', agent: 'backend' },
      { id: 't3',  label: 'Auth middleware',       status: 'active',    agent: 'backend' },
      { id: 't4',  label: 'REST endpoints',        status: 'active',    agent: 'backend' },
      { id: 't5',  label: 'WebSocket hub',         status: 'active',    agent: 'infra' },
      { id: 't6',  label: 'Canvas renderer',       status: 'pending',   agent: null },
      { id: 't7',  label: 'Force simulation',      status: 'pending',   agent: null },
      { id: 't8',  label: 'UI overlays',           status: 'pending',   agent: null },
      { id: 't9',  label: 'Event mapping',         status: 'blocked',   agent: null },
      { id: 't10', label: 'Input handling',       status: 'pending',   agent: null },
      { id: 't11', label: 'Deploy to cluster',    status: 'blocked',   agent: null },
      { id: 't12', label: 'Write tests',          status: 'pending',   agent: 'tester' },
      { id: 't13', label: 'Load testing',         status: 'pending',   agent: null },
      { id: 't14', label: 'Documentation',        status: 'pending',   agent: null },
      { id: 't15', label: 'CI pipeline',          status: 'active',    agent: 'infra' },
    ];

    var demoEdges = [
      // Root -> top-level tasks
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

    for (var i = 0; i < demoTasks.length; i++) {
      var task = demoTasks[i];
      var node = makeNode({
        id: task.id,
        label: task.label,
        status: task.status,
        agent: task.agent,
        radius: radiusForStatus(task.status === 'active' ? 'in_progress' : task.status),
      });
      BrainSimulation.addNode(state, node);
    }

    for (var j = 0; j < demoEdges.length; j++) {
      BrainSimulation.addEdge(state, {
        source: demoEdges[j][0],
        target: demoEdges[j][1],
        strength: 0.6,
        particles: [],
      });
    }

    // Demo agents
    state.agents.push(
      { id: 'architect', color: '#00d4ff', status: 'done',    currentNodeId: 't1' },
      { id: 'backend',   color: '#ff9500', status: 'working', currentNodeId: 't4' },
      { id: 'infra',     color: '#aa66ff', status: 'working', currentNodeId: 't5' },
      { id: 'tester',    color: '#00ff88', status: 'idle',    currentNodeId: 't12' }
    );

    // Periodic demo particles — random edge every 2s
    setInterval(function () {
      if (!state.demoMode) return;
      if (state.edges.length > 0) {
        var edge = state.edges[Math.floor(Math.random() * state.edges.length)];
        var colors = ['#00d4ff', '#ff9500', '#aa66ff', '#00ff88'];
        edge.particles.push({
          t: 0,
          speed: 0.6 + Math.random() * 0.4,
          color: colors[Math.floor(Math.random() * colors.length)],
        });
      }
    }, 2000);
  },
};


// ---------------------------------------------------------------------------
// BrainAPI — Section 7
// ---------------------------------------------------------------------------

var BrainAPI = {

  init: function (state) {
    // No-op. Stateless module.
  },

  // 7.2 — Decompose objective via backend proxy
  decompose: async function (state, objective) {
    BrainUI.addActivity(state, 'decomposing: "' + objective + '"', '#00d4ff');

    // Create the root objective node immediately
    var rootId = 'obj-' + Date.now();
    var rootNode = makeNode({
      id: rootId,
      label: objective,
      status: 'objective',
      root: true,
      radius: 24,
    });
    BrainSimulation.addNode(state, rootNode);

    try {
      var res = await fetch('/api/v1/decompose', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ objective: objective }),
      });

      if (!res.ok) throw new Error('Decompose failed: ' + res.status);
      var result = await res.json();

      // Expected: { tasks: [{ id, subject, description, blockedBy }] }
      var tasks = result.tasks || [];

      // Nucleation sequence: add nodes with 200ms stagger
      for (var i = 0; i < tasks.length; i++) {
        (function (idx) {
          setTimeout(function () {
            var task = tasks[idx];
            var node = makeNode({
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
            var deps = task.blockedBy || [];
            for (var k = 0; k < deps.length; k++) {
              BrainSimulation.addEdge(state, {
                source: deps[k], target: task.id, strength: 0.7, particles: [],
              });
            }

            BrainUI.addActivity(state, 'spawned: "' + task.subject + '"', '#00d4ff');

            // POST to backend to create the task
            var teamName = state._activeTeam || 'default';
            fetch('/api/v1/teams/' + encodeURIComponent(teamName) + '/tasks', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({
                subject: task.subject,
                description: task.description || '',
                blockedBy: task.blockedBy || [],
              }),
            }).catch(function (e) { console.warn('Failed to create backend task:', e); });

          }, idx * 200);
        })(i);
      }

    } catch (e) {
      console.error('Decompose error:', e);
      BrainUI.addActivity(state, 'decomposition failed: ' + e.message, '#ff3366');
      // Root node stays as placeholder
    }
  },
};
