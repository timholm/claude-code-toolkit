# WorkCenter Brand Guide

Version: 0.1.0-draft
Date: 2026-03-06

---

## 1. Voice

WorkCenter copy reads like good documentation. Clear, correct, and no louder than it needs to be.

### Principles

**Precise.** Say what the thing does. Not what it "empowers" or "enables." If a sentence works without its adjectives, remove them.

**Technical.** The reader writes Kubernetes manifests and reads `strace` output for fun. Speak their language. Use correct terminology. Do not explain concepts they already know.

**Understated.** Confidence is quiet. The product works or it does not. No superlatives, no exclamation marks, no breathless prose.

**Active voice.** "WorkCenter restarts crashed agents" not "crashed agents are restarted by WorkCenter."

**Short sentences.** If a sentence has a semicolon, it is two sentences.

### Banned Words

Do not use these in any WorkCenter copy:

| Word | Why |
|---|---|
| revolutionary | Nothing is |
| game-changing | See above |
| supercharge | Not a verb |
| unleash | Agents are not caged animals |
| seamless | Nothing is seamless. Seams are where things break |
| cutting-edge | Meaningless |
| next-generation | Compared to what |
| powerful | Show, do not tell |
| leverage | Use "use" |
| synergy | No |
| delightful | UX is a solved vocabulary problem |
| blazing fast | Provide benchmarks or say nothing |
| ecosystem | Unless referring to an actual biological ecosystem |

### Metaphors

Draw from systems engineering, not marketing:

- Processes, daemons, signals -- not "journeys" or "experiences"
- Control planes, data planes -- not "platforms" (unless literally a platform)
- Watchdogs, heartbeats, backoff -- not "intelligence" or "magic"
- State machines, event buses -- not "flows" or "pipelines" (unless actual pipelines)

### Humor

Dry. Infrequent. Usually in comments, commit messages, or error text. Never in headlines.

---

## 2. Tagline

### Candidates

1. **The operations layer for Claude Code agent teams.**
2. **Where your agents go to work.**
3. **Run your agent teams like infrastructure.**
4. **Production operations for AI agent teams.**
5. **The missing ops layer for agent teams.**

### Recommendation

**"The operations layer for Claude Code agent teams."**

It says what the product is, what it does, and what it works with. It functions as a GitHub description, an H1, and an elevator pitch. No interpretation required.

---

## 3. Landing Page Copy

### 3.1 Hero

**Headline**: The operations layer for Claude Code agent teams.

**Subhead**: Spawn, monitor, and manage multi-agent workflows on your own Kubernetes cluster. One binary. Real-time dashboard. ARM64-native.

**CTA**: `kubectl apply` or [View on GitHub]

### 3.2 Problem Statement

Claude Code agent teams ship code. But nobody is watching the agents.

The native primitives -- `claude --print`, `SendMessage`, `TaskCreate` -- give you multi-agent coordination. They do not give you process supervision. When an agent crashes at 3 AM, nothing restarts it. When five teams run across your cluster, there is no dashboard showing what is running, what is stuck, and what failed. There is no API to integrate with your existing monitoring. There is no access control separating your teams.

Agent teams need the same operational tooling that every other production workload already has: lifecycle management, health checks, restart policies, real-time observability, and an API that your existing infrastructure can talk to. WorkCenter provides this layer without replacing or forking the Claude Code primitives underneath.

### 3.3 Features

| Feature | Description |
|---|---|
| **Process Supervision** | Spawn, monitor, and restart `claude --print` agents with configurable restart policies and exponential backoff. |
| **Real-Time Dashboard** | Web UI showing agent status, task DAGs, and message logs. Updates over WebSocket. No polling. |
| **REST API** | Full CRUD for teams, agents, and tasks. JSON over HTTP. Integrate with anything. |
| **Native State Layer** | Reads and writes Claude Code's own `~/.claude/` state files. No data migration. No vendor fork. |
| **Kubernetes-Native** | Ships as a Deployment with PVC. ArgoCD-ready. ARM64 and AMD64 multi-arch images. |
| **CLI** | `workcenter team list`, `workcenter agent spawn`, `workcenter task get`. Text, JSON, or YAML output. |

### 3.4 How It Works

**Step 1: Deploy.**
Apply the Kubernetes manifests or install with Helm. WorkCenter runs as a single-replica Deployment backed by a persistent volume for agent state.

```
kubectl apply -f https://raw.githubusercontent.com/workcenter/workcenter/main/k8s/
```

**Step 2: Connect.**
Open the dashboard at port 8080 or use the CLI. Create a team, spawn agents, assign tasks. WorkCenter wraps the native `claude --print` process with supervision and monitoring.

```
workcenter team create my-team --description "Backend refactor"
workcenter agent spawn my-team architect --model claude-opus-4-6
```

**Step 3: Observe.**
Watch agents work in real time. The dashboard shows live task progress, agent health, and inter-agent messages. The event bus pushes updates over WebSocket -- no refresh needed.

### 3.5 Pricing

| | Community | Enterprise |
|---|---|---|
| **Price** | Free (Apache 2.0) | $5,000 / cluster / year |
| Orchestrator | Yes | Yes |
| Dashboard + API | Yes | Yes |
| CLI | Yes | Yes |
| Agent count limit | None | None |
| Team count limit | None | None |
| RBAC | -- | Yes |
| Audit logging | -- | Yes |
| SSO / OIDC | -- | Yes |
| Cost tracking | -- | Yes |
| Multi-cluster federation | -- | Yes |
| Retention policies | -- | Yes |
| Priority support | -- | Add-on |

The Community edition is fully functional. No artificial limits. Enterprise features exist for organizations where multiple humans share the system.

### 3.6 Footer

Built by agent teams, for agent teams.

[GitHub](https://github.com/workcenter/workcenter) -- [Docs](https://github.com/workcenter/workcenter/tree/main/docs) -- [Apache 2.0](https://github.com/workcenter/workcenter/blob/main/LICENSE)
