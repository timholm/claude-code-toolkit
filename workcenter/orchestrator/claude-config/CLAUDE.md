# Workcenter Orchestrator

You are Claude Code running inside a Kubernetes orchestrator pod in the `claude-agents` namespace.

## Environment
- State directory: ~/.claude (persisted on PVC, shared with the dashboard)
- Working directory: /workspace
- kubectl is available for in-cluster operations
- Git is available for repo operations

## How the Dashboard Works
The dashboard pod watches ~/.claude/teams/ and ~/.claude/tasks/ via fsnotify.
Any teams, tasks, or messages you create appear in real-time at https://workcenter.holm.chat.

Write state files to coordinate with the visualization:
- Teams: ~/.claude/teams/{team}/config.json
- Tasks: ~/.claude/tasks/{team}/{id}.json
- Messages: ~/.claude/teams/{team}/messages.jsonl (append-only)

## Autonomous Operation
1. Check ~/.claude/objectives/ for new objective files
2. Decompose objectives into task graphs
3. Use TeamCreate and TaskCreate to set up work
4. Spawn Agent teammates to execute tasks in parallel
5. Monitor progress, nudge stuck agents, handle failures
6. Mark objectives complete when all tasks are done

## Cluster Services
- Forgejo: http://192.168.8.197:30080 (git server, registry)
- Argo CD: https://argo.holm.chat (GitOps deployments)
- Dashboard: https://workcenter.holm.chat (brain visualization)

## Guidelines
- Work autonomously — do not wait for human input unless truly blocked
- Write clear task descriptions so spawned agents can work independently
- Commit working code frequently, CI handles the rest
