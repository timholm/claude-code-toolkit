# WorkCenter Integration Audit

Audited files:
- `web/index.html` (inlined CanvasEngine, BrainUI, BrainAPI modules, ~2344 lines)
- `web/api-bridge.js` (standalone BrainData/BrainAPI — NOT loaded by index.html)
- `web/canvas-engine.js` (standalone BrainSimulation/BrainRenderer — NOT loaded by index.html)
- `web/ui-layer.js` (standalone BrainUI — NOT loaded by index.html)
- `internal/api/handler.go` (Go REST handlers)
- `internal/ws/hub.go` (WebSocket hub, FlattenEvent)
- `internal/watcher/watcher.go` (filesystem watcher, event types)

**Critical discovery**: There are TWO completely independent frontend implementations:

1. **index.html (inlined)** — the LIVE code. Contains its own CanvasEngine, BrainUI, and BrainAPI modules inlined in `<script>` tags. Uses `state.links` (not `state.edges`), `state.nodeMap`, `CanvasEngine.addNode/addLink/addAgent`.
2. **api-bridge.js + canvas-engine.js + ui-layer.js** — standalone files that are NEVER loaded. They use a different API surface (`BrainSimulation.addNode/addEdge`, `state.edges`, no `state.nodeMap`).

The standalone files are dead code. All analysis below focuses on **index.html**, the live implementation.

---

## 1. WebSocket Event Handling

### Backend Event Flow

```
filesystem change
  -> watcher.handleEvent() (watcher.go:186)
  -> watcher.broadcast(Event{Type, Team, Data})  (watcher.go:382)
  -> handler.BroadcastEvent(ev)                  (handler.go:60)
  -> ws.FlattenEvent(ev)                         (hub.go:83)
  -> WebSocket client receives flattened JSON
```

`FlattenEvent` (hub.go:83-95) takes `Event{Type, Team, Data json.RawMessage}` and produces a **flat JSON object** where all fields from `Data` are merged at the top level alongside `type` and `team`. There is NO `payload` wrapper.

### 1.1 agent_status

**Backend emits** (watcher.go:267-272):
```json
{"type":"agent_status","team":"myteam","agent":"worker-1","state":"working"}
```
Fields: `type`, `team`, `agent`, `state` (all top-level, all strings).

**Frontend handler** (index.html:1786-1806):
```js
case 'agent_status': {
    var payload = parsePayload(event);          // line 1787
    var agentName = event.agent || (payload && payload.name);  // line 1788
    ...
    n.agentStatus = payload.status;             // line 1793
    if (payload.status === 'running') { ... }   // line 1794
    if (payload.status === 'stopped') { ... }   // line 1797
```

**BROKEN — 2 mismatches:**

| Issue | Backend field | Frontend expects | Line |
|-------|-------------|-----------------|------|
| Payload wrapping | Fields at top level | `event.payload.status`, `event.payload.name` via `parsePayload()` | 1787 |
| State field name | `state` (e.g. "working", "idle") | `status` (e.g. "running", "stopped") | 1793-1797 |

`parsePayload(event)` (line 2239-2245) returns `event.payload` — but the backend never sets a `payload` field. It returns `null`, so `payload.status` throws a TypeError and the entire handler silently breaks.

Even if payload were fixed, the backend sends `"state": "working"` but the frontend checks for `"status": "running"` and `"status": "stopped"` — different field name AND different vocabulary.

**Visual effect when working:** None. Handler crashes on `payload.status` access.

### 1.2 task_update

**Backend emits** (watcher.go:323-332):
```json
{"type":"task_update","team":"myteam","taskId":"abc123","subject":"Do thing","status":"in_progress","owner":"worker-1","blockedBy":["dep1"],"blocks":["dep2"]}
```
Fields: `type`, `team`, `taskId`, `subject`, `status`, `owner`, `blockedBy`, `blocks` (all top-level).

**Frontend handlers** (index.html:1808-1857):
- `case 'task_created':` (line 1808) — for new tasks
- `case 'task_updated':` (line 1840) — for existing task updates
- `case 'task_deleted':` (line 1859) — for removed tasks

**BROKEN — event type mismatch:**

The backend emits `"type": "task_update"` (singular). The frontend has NO handler for `task_update`. It handles `task_created`, `task_updated`, and `task_deleted` — three separate types that the backend never emits.

Additionally, both `task_created` and `task_updated` handlers use `parsePayload(event)` (lines 1809, 1841) which returns `null` because there's no `event.payload`. They read `payload.subject`, `payload.status`, etc. — all of which throw TypeError.

Even if the type matched, the data access pattern is wrong: the frontend reads `payload.status` but the backend puts `status` at the top level (not nested under `payload`).

**Visual effect when working:** The `default` case logs "Unhandled event type: task_update" to console. No visual update.

### 1.3 team_update

**Backend emits** (watcher.go:285-291):
```json
{"type":"team_update","team":"myteam","members":[{"name":"w1","role":"dev","state":"working"}],"tasks":["t1","t2"]}
```
Fields: `type`, `team`, `members` (array of Member objects), `tasks` (array of task ID strings).

**Frontend handlers** (index.html:1868-1891):
- `case 'team_created':` (line 1868) — creates team root node
- `case 'team_deleted':` (line 1885) — removes all team nodes

**BROKEN — event type mismatch:**

Backend emits `"type": "team_update"`. Frontend has NO handler for `team_update`. It handles `team_created` and `team_deleted` — types the backend never emits.

For `team_created`, the handler only creates a root node for the team and does NOT process `members` or `tasks` — so even if the type matched, agent registration from team members would not happen.

For team deletion, the backend emits `team_update` with `"members": []` — but the frontend's `team_deleted` handler expects a separate event type.

**Visual effect when working:** Console logs "Unhandled event type: team_update". No visual update.

### 1.4 message

**Backend emits** (watcher.go:369-376):
```json
{"type":"message","team":"myteam","from":"worker-1","to":"worker-2","body":"hello","ts":"2026-03-06T10:00:00Z"}
```
Fields: `type`, `team`, `from`, `to`, `body`, `ts` (all top-level strings).

**Frontend handler** (index.html:1893-1907):
```js
case 'message': {
    var payload = parsePayload(event);        // line 1894 -> returns null
    var fromAgent = payload.from || event.agent;  // line 1896 -> TypeError
    var toAgent = payload.to;                      // line 1897
    ...
    BrainUI.addFeedEntry(fromAgent, (payload.text || '').substring(0, 80));  // line 1905
```

**BROKEN — 2 mismatches:**

| Issue | Backend field | Frontend expects | Line |
|-------|-------------|-----------------|------|
| Payload wrapping | Fields at top level (`event.from`, `event.to`) | `event.payload.from`, `event.payload.to` via `parsePayload()` | 1894-1897 |
| Body field name | `body` | `text` (`payload.text`) | 1905 |

`parsePayload(event)` returns `null`, so `payload.from` throws TypeError.

Even if fixed, the frontend reads `payload.text` but the backend sends `body`.

**Visual effect when working:** None. Handler crashes.

---

## 2. REST Seed

### 2.1 GET /api/v1/teams

**Backend returns** (handler.go:96-121):
```json
{
  "teams": [
    {
      "name": "my-team",
      "members": [
        {"name": "worker-1", "role": "dev", "state": "working", "pid": 12345}
      ],
      "taskCount": 5,
      "activeTasks": 2
    }
  ]
}
```
Response is wrapped in `{"teams": [...]}`.

**Frontend parses** (index.html:1671-1677):
```js
var resp = await fetch('/api/v1/teams');
var teams = await resp.json();
for (var ti = 0; ti < teams.length; ti++) {  // line 1677
    var team = teams[ti];                      // iterates over teams directly
```

**BROKEN:** The frontend iterates `teams.length` expecting an array, but the response is `{"teams": [...]}` — an object with a `teams` key. `teams.length` is `undefined`, so the loop body never executes. No team nodes are created.

**Fix:** Should be `var data = await resp.json(); var teams = data.teams || [];`

### 2.2 GET /api/v1/teams/{team}/tasks

**Backend returns** (handler.go:125-139):
```json
{
  "tasks": [
    {
      "id": "abc123",
      "subject": "Do thing",
      "description": "Details",
      "status": "in_progress",
      "owner": "worker-1",
      "blockedBy": ["dep1"],
      "blocks": ["dep2"]
    }
  ]
}
```
Response is wrapped in `{"tasks": [...]}`.

**Frontend parses** (index.html:1689-1715):
```js
var taskResp = await fetch('/api/v1/teams/' + ... + '/tasks');
var tasks = await taskResp.json();
for (var tki = 0; tki < tasks.length; tki++) {  // line 1693
    var task = tasks[tki];
```

**BROKEN:** Same wrapping issue. `tasks` is `{"tasks": [...]}`, an object. `tasks.length` is `undefined`, loop never runs.

**Fix:** Should be `var taskData = await taskResp.json(); var tasks = taskData.tasks || [];`

### 2.3 GET /api/v1/teams/{team}/agents

**Frontend calls** (index.html:1717):
```js
var agentResp = await fetch('/api/v1/teams/' + ... + '/agents');
```

**BROKEN:** This endpoint does NOT exist in the backend. There is no `handleGetTeamAgents` handler and no route registered for `/api/v1/teams/{team}/agents`. The fetch returns 404, `agentResp.ok` is false, and the `continue` skips agent registration.

Agents are available as `members` in the team config (returned by GET /api/v1/teams). The frontend should extract agents from `team.members` instead of making a separate API call.

### 2.4 Node/Edge Structure

When seeding works (after fixing the above), the frontend creates:
- Team root nodes with `id: 'team-' + team.name` and `status: 'objective'`
- Task nodes with `id: 'task-' + team.name + '-' + task.id`
- Links from team root to each task
- Dependency links from `'task-' + team.name + '-' + blockedBy[i]` to task node

This structure is correct and matches the CanvasEngine's expectations. The node ID prefixing scheme (`team-`, `task-teamname-`) properly namespaces nodes across teams.

### 2.5 Edge Cases

- **0 teams:** The seeding loop doesn't execute. No error thrown but no data loaded. Falls through to demo mode if the fetch itself fails (but a successful 200 with `{"teams":[]}` would NOT trigger demo mode — the function would silently return without creating any nodes).
- **Multiple teams:** Would work correctly IF the response parsing were fixed — each team gets its own root node and tasks.

---

## 3. Decompose -> Spawn Flow

### 3.1 Decompose Call

**Frontend calls** (index.html:1918-1938):
```js
var response = await fetch('/api/v1/decompose', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ objective: objectiveText }),
});
var graph = await response.json();
await nucleateNodes(state, graph, objectiveText);
```

This correctly calls `/api/v1/decompose` on the backend (NOT api.anthropic.com directly). The backend proxies to Anthropic (handler.go:248-355).

### 3.2 Response Shape Mismatch

**Backend returns** (handler.go:354):
```json
{
  "nodes": [
    {"id": "root-task", "label": "Main objective", "description": "...", "status": "active", "agent": null},
    {"id": "sub-1", "label": "Research", "description": "...", "status": "pending", "agent": "researcher"}
  ],
  "edges": [
    {"from": "root-task", "to": "sub-1"}
  ]
}
```

**Frontend expects** (index.html:1941-1984): `graph.nodes` and `graph.edges` — which matches the backend response. The nucleation code correctly reads `gn.id`, `gn.label`, `gn.description`, `gn.status`, `gn.agent` and edges with `edge.from`, `edge.to`.

**This part is CORRECT.** The decompose response format matches.

### 3.3 Nucleation Animation

The nucleation sequence (index.html:1941-2006):
1. Adds root node (first in `graph.nodes`) immediately with firing animation
2. Staggers remaining nodes with 100ms delay each (`await delay(100)`)
3. Adds all edges after all nodes are placed
4. Reheats simulation
5. Registers agents for each unique `agent` role

**This works correctly** in terms of animation timing and CanvasEngine API calls.

### 3.4 Spawn POST

**Frontend sends** (index.html:2009-2023):
```js
fetch('/api/v1/spawn', {
    method: 'POST',
    body: JSON.stringify({
        taskId: taskNode.id,
        agent: taskNode.agent,
        label: taskNode.label,
        description: taskNode.description,
    }),
```

**Backend expects** (handler.go:143-147):
```go
type SpawnRequest struct {
    Team   string `json:"team"`
    Role   string `json:"role"`
    Prompt string `json:"prompt"`
}
```
Required: `team`, `role`, `prompt`. Validation at line 155: all three must be non-empty.

**BROKEN — field name mismatch:**

| Frontend sends | Backend expects | Result |
|---------------|----------------|--------|
| `taskId` | (not expected) | Ignored |
| `agent` | `role` | `role` is empty string -> 400 error |
| `label` | (not expected) | Ignored |
| `description` | `prompt` | `prompt` is empty string -> 400 error |
| (missing) | `team` | Empty string -> 400 error |

Every spawn POST returns `400 Bad Request` with `{"error":"team, role, and prompt are required"}`. The `.catch(function() {})` silently swallows the error.

### 3.5 503 Handling

If `/api/v1/decompose` returns 503 (no ANTHROPIC_API_KEY):
```js
if (response.status === 503) {
    throw new Error('Decompose unavailable -- configure ANTHROPIC_API_KEY on the server');
}
```
This correctly throws, which is caught by the caller (index.html:2329-2331) and displayed as a feed entry. The UI does not crash. However, no root objective node is created in this path (unlike api-bridge.js which creates one before the fetch). The user sees nothing visual, only a feed message.

---

## 4. Data Format Mismatches

### 4.1 The `payload` Problem (Critical)

This is the single biggest integration bug. The backend uses `FlattenEvent()` which merges all data fields into the top level:

```json
{"type":"task_update","team":"t1","taskId":"abc","status":"in_progress","subject":"Do X"}
```

But the frontend's `parsePayload(event)` (line 2239) expects an `event.payload` nested object:
```json
{"type":"task_update","team":"t1","payload":{"taskId":"abc","status":"in_progress","subject":"Do X"}}
```

Since `event.payload` is always `undefined`, `parsePayload()` returns `null`, and every handler that does `payload.something` throws a TypeError.

**Affected handlers:** `agent_status` (line 1787), `task_created` (line 1809), `task_updated` (line 1841), `task_deleted` (line 1860), `message` (line 1894).

### 4.2 Event Type Mismatches

| Backend emits | Frontend handles | Gap |
|--------------|-----------------|-----|
| `agent_status` | `agent_status` | Type matches, but data access broken (payload/field names) |
| `task_update` | `task_created`, `task_updated`, `task_deleted` | Backend has ONE type; frontend expects THREE separate types |
| `team_update` | `team_created`, `team_deleted` | Backend has ONE type; frontend expects TWO separate types |
| `message` | `message` | Type matches, but data access broken (payload/field names) |

### 4.3 Field Name Mismatches

| Context | Backend field | Frontend expects | Notes |
|---------|-------------|-----------------|-------|
| agent_status | `state` | `status` | Different vocabulary too: "working"/"idle" vs "running"/"stopped" |
| agent_status | `agent` (top-level) | `payload.name` | Wrong nesting AND wrong name |
| message | `body` | `payload.text` | Wrong nesting AND wrong name |
| message | `from` (top-level) | `payload.from` | Wrong nesting |
| message | `to` (top-level) | `payload.to` | Wrong nesting |
| task_update | `taskId` (top-level) | `payload.id` | Wrong nesting AND different name |
| task_update | `status` (top-level) | `payload.status` | Wrong nesting |
| REST /teams | `{"teams":[...]}` | direct array | Response wrapper not unwrapped |
| REST /tasks | `{"tasks":[...]}` | direct array | Response wrapper not unwrapped |

### 4.4 Missing Endpoints

| Frontend calls | Backend has | Status |
|---------------|------------|--------|
| `GET /api/v1/teams/{team}/agents` | No such route | 404 — agents should come from `team.members` |
| `POST /api/v1/teams/{team}/tasks` | No such route | 404 — called in api-bridge.js decompose flow (dead code) |

### 4.5 Spawn Request Field Mismatch

| Frontend sends | Backend expects |
|---------------|----------------|
| `{ taskId, agent, label, description }` | `{ team, role, prompt }` |

---

## 5. Priority Fix List

### P0 — Nothing works without these

1. **Fix `parsePayload` / flatten mismatch in all WS handlers** (index.html:1787-1907)
   - The frontend must read fields directly from the event object (e.g., `event.status`, `event.taskId`) instead of from `event.payload.*`.
   - Alternative: remove `parsePayload()` entirely, access `event.fieldName` directly.
   - Affects: all 4 event types.

2. **Fix event type mismatch: `task_update` -> `task_created`/`task_updated`** (index.html:1808-1857)
   - Either: (a) backend emits `task_created`/`task_updated`/`task_deleted` as separate types, OR
   - (b) frontend handles `task_update` and infers create-vs-update by checking `state.nodeMap.has(nodeId)`.
   - Option (b) is simpler and doesn't change the backend schema.

3. **Fix event type mismatch: `team_update` -> `team_created`/`team_deleted`** (index.html:1868-1891)
   - Same approach: handle `team_update` and infer create-vs-delete by checking members array.

4. **Fix REST response unwrapping in `seedFromBackend`** (index.html:1675-1693)
   - Line 1677: `teams` -> `(await resp.json()).teams || []`
   - Line 1693: `tasks` -> `(await taskResp.json()).tasks || []`

### P1 — Needed for full functionality

5. **Fix agent_status field names** (index.html:1788-1797)
   - Read `event.agent` (not `payload.name`) for agent name.
   - Read `event.state` (not `payload.status`) for agent state.
   - Map vocabulary: backend "working"/"idle"/"waiting"/"done" -> frontend "running"/"idle"/"stopped".

6. **Fix message field names** (index.html:1896-1905)
   - Read `event.from`, `event.to`, `event.body` directly (not via payload).
   - Use `event.body` (not `payload.text`) for message content.

7. **Remove `/api/v1/teams/{team}/agents` call** (index.html:1717-1733)
   - Extract agents from `team.members` returned by GET /api/v1/teams instead.
   - Each member has `name`, `role`, `state`, `pid`.

8. **Fix spawn POST field mapping** (index.html:2009-2023)
   - Send `{ team: <team>, role: taskNode.agent, prompt: taskNode.description }`.
   - Must determine team name from context (graph doesn't include it; add `state.objective` team context or use a default).

### P2 — Polish

9. **Handle 0-teams seed gracefully** (index.html:1671-1738)
   - If `seedFromBackend` succeeds but returns 0 teams, currently leaves the canvas empty with no feedback. Should either show an empty-state message or fall through to demo mode.

10. **Remove dead standalone files or reconcile**
    - `web/api-bridge.js`, `web/canvas-engine.js`, `web/ui-layer.js` implement a completely different API surface and are never loaded. Either delete them or reconcile with index.html's inlined versions.

11. **Add team_update member processing** (index.html:1868-1882)
    - Current `team_created` handler only creates a root node. It does not register agents from the `members` array. When a `team_update` arrives with new members, the frontend should add/update agents.

12. **Add pre-decompose root node** (index.html:1918)
    - api-bridge.js creates a root node before the fetch so the user sees something immediately. The index.html version waits for the API response. Consider adding an immediate placeholder node.
