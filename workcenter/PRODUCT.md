# WorkCenter Product Strategy

Version: 0.1.0-draft
Date: 2026-03-06

---

## 1. Ideal Customer Profile (ICP)

### Primary Buyer

**Title**: DevOps Engineer, Platform Engineer, or Infrastructure Lead at a software company that has adopted Claude Code for development workflows.

**Environment**:

| Attribute | Requirement |
|---|---|
| Team size | 10-200 engineers |
| Infrastructure | Self-hosted Kubernetes (K3s, kubeadm, bare metal, ARM64 or x86_64) |
| AI coding adoption | Already using Claude Code; exploring or actively running multi-agent workflows |
| GitOps maturity | ArgoCD or Flux in production |
| Observability | Prometheus, Grafana, or equivalent already deployed |
| Tooling comfort | Helm, kubectl, container registries, CI/CD pipelines |
| Security posture | Requires on-prem data residency; no cloud vendor lock-in; audit requirements |

### Why They Need WorkCenter

Claude Code agent teams are powerful but operationally invisible. The native primitives (`claude --print`, `~/.claude/` state files, `SendMessage`, `TaskCreate`) have no process supervision, no web UI, no centralized event stream, no multi-node coordination, and no access controls. The platform engineer running five agent teams across a cluster has no dashboard, no alerting, no restart-on-failure, and no audit trail.

WorkCenter fills the gap between "Claude Code can do this" and "we can run this reliably in production."

### Disqualifying Signals

- Cloud-only shops using managed Kubernetes (EKS/GKE/AKS) with no interest in self-hosting — they will wait for Anthropic to build hosted orchestration
- Solo developers or teams under 5 — the overhead of a platform tool is not justified
- Teams not yet using Claude Code — WorkCenter is not an AI adoption tool, it is an operations tool for teams that already have agents running

---

## 2. Open-Core Tier Definitions

### Community Edition (Free, Apache 2.0)

Everything a single operator needs to run agent teams on one cluster.

| Component | What's Included |
|---|---|
| Orchestrator | Spawn, kill, restart agents. Process monitoring. Exponential backoff. Configurable restart policies. |
| State Layer | Read/write Claude Code native `~/.claude/` state files. File-level locking for concurrent access. |
| Event Bus | fsnotify watcher converting file mutations into typed events. 50ms debounce. Fan-out to subscribers. |
| Dashboard | Web UI: team list, agent status cards, task board (DAG view), message log. Controls: spawn, kill, nudge, task CRUD. |
| CLI | `workcenter` binary with `team`, `agent`, `task`, `logs`, `status` subcommands. JSON/YAML/text output. |
| REST API | Full `/api/v1` surface: teams, agents, tasks, messages. WebSocket at `/ws` for real-time events. |
| K8s Manifests | Deployment, Service (NodePort), PVC, Namespace. ArgoCD Application manifest. |
| Container Image | Multi-stage Dockerfile. ARM64 + AMD64. Distroless base with embedded Claude CLI. |
| Single-cluster | One orchestrator instance managing one state directory. |

### Enterprise Edition (Paid License)

Operational controls for teams and organizations running agent workloads at scale across environments.

| Feature | Description | Why It's Enterprise |
|---|---|---|
| RBAC | Role-based access per team: admin, operator, viewer. API and dashboard enforce permissions. | Single-tenant MVP needs no access control. Multi-team orgs do. |
| Audit Logging | Append-only, tamper-evident log of all API mutations. Actor, timestamp, diff, source IP. Configurable retention (30/90/365 days). | Write amplification cost. Compliance requirement, not operational one. |
| SSO/OIDC | Authentication via OIDC provider (Okta, Azure AD, Google Workspace). Maps OIDC groups to WorkCenter roles. | Solo operators use Cloudflare Access. Orgs need identity federation. |
| Multi-Cluster Federation | Federated control plane across multiple WorkCenter instances. Unified dashboard showing all clusters. Cross-cluster task coordination. | Requires distributed state layer and cluster-aware routing. Fundamentally different architecture. |
| Cost Tracking | Per-agent, per-session, per-team token usage and estimated spend. Parse Claude API responses for input/output token counts. Dashboard charts with daily/weekly/monthly rollups. | Requires API response parsing and aggregation pipeline. Critical for budget accountability, not for running agents. |
| Retention Policies | Automated cleanup of completed tasks, old messages, expired team configs. Configurable per-team TTLs. | Manual cleanup is fine for a solo operator. At scale, state accumulation becomes a storage and performance problem. |
| Priority Support | Dedicated Slack channel, 4-hour response SLA for critical issues, quarterly architecture reviews. | Support costs require revenue to sustain. |

### Tier Boundary Defense

The boundary is drawn at **organizational complexity**. A single engineer running agent teams needs the orchestrator, dashboard, and CLI. An organization running agent teams needs access control, audit trails, identity federation, cost visibility, and multi-environment coordination. These features require meaningful additional engineering and ongoing maintenance, and they only matter when multiple humans share the system.

The Community edition is fully functional, not crippled. There is no artificial limitation on agent count, team count, or API rate. The enterprise features are genuinely new capabilities, not unlocks.

---

## 3. Pricing

### Model: Per-Cluster Annual License

| Dimension | Decision | Rationale |
|---|---|---|
| Unit | Per cluster | Agents aren't humans (per-seat is nonsensical). Clusters are the natural unit of infrastructure. |
| Metering | None | Self-hosted means we cannot meter usage. License is binary: active or not. |
| Billing cycle | Annual | Enterprise infrastructure tools are budget line items, not monthly expenses. Annual contracts reduce churn and support load. |
| Scaling | Tiered by cluster count | Volume discounts at 5+ and 20+ clusters. |

### Price Points

| Tier | Clusters | Price per Cluster / Year | Notes |
|---|---|---|---|
| Starter | 1-4 | $5,000 | Entry point for a single platform team |
| Growth | 5-19 | $4,000 | 20% volume discount |
| Scale | 20+ | $3,000 | 40% discount; dedicated support engineer assigned |

**Included in all tiers**: All enterprise features, unlimited agents/teams per cluster, software updates for the license term, email support.

**Add-ons**:

| Add-on | Price / Year |
|---|---|
| Priority Support (4hr SLA, dedicated Slack) | $10,000 |
| Architecture Review (quarterly, 2hr session) | $8,000 |

### Pricing Rationale

- $5,000/cluster/year is positioned below Rancher (~$2,000-2,800/node/year for a multi-node cluster) and well below OpenShift
- Comparable to Kubecost Enterprise, Loft, and other single-purpose K8s platform tools
- Low enough to be approved by a platform team lead without VP sign-off at most orgs
- High enough to sustain a small engineering team (100 clusters at growth tier = $400K ARR)

---

## 4. Competitive Positioning

### Landscape

The multi-agent AI coding space in 2026 has four categories of tools. WorkCenter occupies a distinct layer that none of the others cover.

### Comparison Matrix

| Capability | WorkCenter | Gastown | Multiclaude | Overstory | Claude Code Agent Teams (native) |
|---|---|---|---|---|---|
| **Layer** | Operations / platform | Workspace / IDE | CI / orchestration | Orchestration / CLI | Runtime primitive |
| **Agent lifecycle (spawn/kill/restart)** | Yes (process supervision, restart policies, exponential backoff) | Yes (Mayor manages rigs) | Yes (supervisor assigns to subagents) | Yes (coordinator + watchdog daemon) | Manual (user runs `claude` commands) |
| **Web dashboard** | Yes (real-time, WebSocket) | No (terminal-native) | No | No | No |
| **REST API** | Yes (full CRUD) | No | No | No | No |
| **Task visibility** | Yes (DAG view, status board) | Partial (via git hooks) | No (CI pass/fail only) | Partial (SQLite mail) | Yes (TaskList/TaskGet, but no UI) |
| **Kubernetes-native** | Yes (Deployment, PVC, ArgoCD) | No (local workstation) | No (CI environment) | No (local tmux) | No |
| **ARM64 support** | Yes (primary target) | No | No | No | Yes (Claude Code runs anywhere Node runs) |
| **Self-hosted** | Yes (entire stack) | Yes (local) | Partial (needs CI infra) | Yes (local) | Yes (local) |
| **Multi-cluster** | Enterprise tier | No | No | No | No |
| **Cost tracking** | Enterprise tier | No | No | No | No |
| **RBAC / audit** | Enterprise tier | No | No | No | No |
| **Open source** | Community tier (Apache 2.0) | Yes (MIT) | Yes | Yes | No (proprietary binary) |

### Per-Competitor Analysis

**Gastown** (Steve Yegge, January 2026)
- *What it is*: Multi-agent workspace manager built around a "Mayor" coordinator and git-backed "rigs." Desktop-native, designed for experienced practitioners running many Claude Code instances locally.
- *Overlap*: Agent coordination, task distribution, persistent agent identity.
- *Difference*: Gastown is a local developer tool — it runs on your laptop. WorkCenter is infrastructure — it runs on your cluster. Gastown helps you manage agents interactively. WorkCenter manages agents as production workloads with process supervision, restart policies, and operational dashboards.
- *Positioning*: Complementary. A developer using Gastown locally might deploy production agent workflows via WorkCenter on their cluster. Gastown is the IDE; WorkCenter is the operations layer.

**Multiclaude** (Dan Lorenc)
- *What it is*: Multi-agent orchestrator with a CI-ratchet philosophy — agents work in supervisor/subagent mode, PRs are auto-merged when CI passes. Singleplayer (auto-merge) or multiplayer (human review) modes.
- *Overlap*: Agent orchestration, multi-agent coordination.
- *Difference*: Multiclaude is a CI workflow tool — it cares about PRs, branches, and test results. WorkCenter is an operations tool — it cares about process health, state visibility, and lifecycle management. Multiclaude does not provide a dashboard, API, or Kubernetes deployment model.
- *Positioning*: Adjacent. Multiclaude decides *what work agents do* (PR-driven). WorkCenter manages *how agents run* (process supervision, observability). A team could use both: Multiclaude for CI-driven agent workflows, WorkCenter for operational oversight of the agents running those workflows.

**Overstory** (Jaymin West)
- *What it is*: Multi-agent orchestrator using instruction overlays, tool-call guards, and a SQLite-based inter-agent messaging system. Runtime-agnostic (adapters for Claude Code, other runtimes). Each agent runs in an isolated git worktree via tmux.
- *Overlap*: Agent coordination, process health monitoring (watchdog daemon), inter-agent messaging.
- *Difference*: Overstory is a developer CLI tool that runs locally via tmux. It does not provide a web dashboard, REST API, or Kubernetes deployment model. Its SQLite messaging system is local-only.
- *Positioning*: Overstory addresses similar orchestration problems but at the local development layer. WorkCenter operates at the infrastructure layer with Kubernetes-native deployment, persistent storage, and network-accessible APIs.

**Claude Code Agent Teams (Native Anthropic)**
- *What it is*: First-party experimental feature (Opus 4.6). Team lead coordinates teammates via `SendMessage`, `TaskCreate`, and shared state in `~/.claude/teams/`. Agents message each other directly, claim tasks from shared lists.
- *Overlap*: This is WorkCenter's foundation. WorkCenter reads and writes the same state files.
- *Difference*: Claude Code provides the runtime primitives but no operational tooling. No process supervision, no restart-on-failure, no web UI, no REST API, no multi-node support, no access controls, no cost tracking.
- *Positioning*: WorkCenter is the operations layer for Claude Code agent teams. It does not replace or fork the native primitives — it wraps them with the infrastructure needed to run them reliably in production. As Anthropic evolves the native team features, WorkCenter evolves with them.

### One-Line Positioning

**WorkCenter is the operations layer that Claude Code agent teams are missing.** Gastown is the IDE. Multiclaude is the CI ratchet. Overstory is the local orchestrator. WorkCenter is the production platform.

---

## 5. Go-To-Market

### Phase 1: Open Source Launch (Months 1-2)

**Action**: Ship the Community Edition on GitHub under Apache 2.0.

| Activity | Detail |
|---|---|
| GitHub repo | `workcenter/workcenter` — clean README, ARCHITECTURE.md, quickstart guide |
| Launch post | Technical blog post: "We built the operations layer for Claude Code agent teams." Show the architecture, the dashboard, the real-time event system. No marketing language. |
| Hacker News | Post the blog. The self-hosted + ARM64 + Kubernetes angle resonates with HN. |
| Dogfooding proof | WorkCenter is built by WorkCenter agent teams. Show this in the README: "This repo was developed by a 4-agent team managed by WorkCenter itself." Include a screenshot of the dashboard showing the team that built the product. |
| Container image | Published to GitHub Container Registry (`ghcr.io/workcenter/workcenter`). ARM64 + AMD64 multi-arch manifest. |

### Phase 2: Community Building (Months 2-4)

| Activity | Detail |
|---|---|
| Blog series | Practical posts: "Running 10 Claude Code agents on a Raspberry Pi cluster," "GitOps for agent teams with ArgoCD," "Cost tracking agent workloads." |
| CNCF ecosystem | Submit to CNCF Landscape under App Definition & Development. |
| KubeCon talk | CFP for KubeCon NA/EU: "Kubernetes as an Agent Runtime: Operating Multi-Agent AI Workflows on Bare Metal." |
| Discord/Slack | Community channel for users and contributors. |
| Integration guides | How-to docs for: ArgoCD, Flux, Prometheus (metrics endpoint), Grafana (dashboard template), Cloudflare Tunnel. |

### Phase 3: Enterprise Launch (Months 4-6)

| Activity | Detail |
|---|---|
| Enterprise features | RBAC, audit logging, SSO/OIDC, cost tracking — built and tested. |
| Direct outreach | Identify platform engineering teams at companies known to use Claude Code. LinkedIn, conference connections, GitHub stars analysis. |
| Case studies | 2-3 early adopters running WorkCenter in production. Concrete numbers: agents managed, uptime, cost savings from restart policies. |
| Pricing page | Simple, public pricing. No "contact us for a quote." |
| Trial | 30-day enterprise trial, no credit card. Self-serve activation via license key. |

### Phase 4: Expansion (Months 6-12)

| Activity | Detail |
|---|---|
| Multi-cluster federation | Ship the headline enterprise feature. |
| Partner integrations | Gastown integration (WorkCenter as backend for Gastown rigs). Multiclaude integration (WorkCenter managing agents that Multiclaude orchestrates). |
| Marketplace | List on AWS Marketplace, Replicated, and similar for enterprise procurement. |
| Contributor program | Bounties for community contributions to the open-source core. |

### Distribution Strategy

| Channel | Audience | Conversion Path |
|---|---|---|
| GitHub | Individual engineers, OSS contributors | Star -> Install -> Dashboard screenshot on Twitter -> Team adoption |
| Technical blog | Platform engineers searching for agent orchestration | SEO -> Blog -> GitHub -> Install |
| KubeCon / DevOps conferences | Infrastructure decision-makers | Talk -> Hallway conversation -> Trial |
| Direct outreach | Platform team leads at 50-200 eng orgs | LinkedIn -> Demo -> Trial -> Annual contract |
| Community (Discord) | Active users and contributors | Support -> Advocacy -> Enterprise referral |

### Key Metrics

| Metric | Target (Month 6) | Target (Month 12) |
|---|---|---|
| GitHub stars | 2,000 | 8,000 |
| Active installations (telemetry opt-in) | 200 | 1,000 |
| Enterprise customers | 3 | 15 |
| ARR | $15K | $150K |

---

## 6. Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| Anthropic builds native orchestration into Claude Code | High | High | WorkCenter's value is Kubernetes-native ops, not just orchestration. If Anthropic ships a dashboard, we still own process supervision, multi-cluster, RBAC, and self-hosted deployment. Stay close to the native primitives — don't fork. |
| Agent teams feature stays experimental / gets removed | Low | Critical | WorkCenter's state layer reads standard JSON files. If the file format changes, we adapt. If teams are removed entirely, WorkCenter's orchestrator still provides value as a process manager for `claude --print`. |
| Market too small (not enough teams running self-hosted K8s + Claude Code) | Medium | High | ARM64/self-hosted is the wedge, not the ceiling. Support managed K8s (EKS/GKE/AKS) as a follow-on. The ICP expands as AI coding adoption grows. |
| Open-source competitors copy features | Medium | Medium | Speed of execution and community trust matter more than feature lists. First mover in the "K8s operations layer for agent teams" niche. |
| Enterprise sales cycle too long for bootstrapped team | Medium | Medium | Keep community edition fully functional. Revenue from priority support and architecture reviews can bridge while enterprise pipeline builds. |
