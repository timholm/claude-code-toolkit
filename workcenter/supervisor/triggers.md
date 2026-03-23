# Trigger Configuration

This document describes how the WorkCenter supervisor agent detects and processes
external triggers from Slack, Gmail, Google Calendar, and Git webhooks.

## Slack

### Channels to Monitor
- `#workcenter-tasks` -- Primary channel for submitting work requests
- `#workcenter-alerts` -- Receive escalation and error notifications

### Trigger Keywords
Messages in monitored channels are processed as objectives when they:
- Mention `@workcenter` or contain the word `workcenter`
- Start with `!` (command prefix, e.g., `!deploy`, `!build`, `!fix`)
- Contain action words: `deploy`, `build`, `fix`, `refactor`, `test`, `review`

### Environment Variables
| Variable | Description | Example |
|---|---|---|
| `SLACK_BOT_TOKEN` | Bot OAuth token with `channels:history`, `chat:write` scopes | `xoxb-...` |
| `SLACK_CHANNELS` | Comma-separated channel IDs to monitor | `C01234,C05678` |

### MCP Integration
When running as the supervisor agent with MCP tools, the decision loop uses:
- `slack_search_channels` -- Find channels by name
- `slack_read_channel` -- Read recent messages from monitored channels
- `slack_send_message` -- Acknowledge requests and post results

### Reply Behavior
- Acknowledge in-thread immediately when an objective is detected
- Post completion summary as a thread reply with cost info
- Post errors/escalations to `#workcenter-alerts`

---

## Gmail

### Search Queries
- Default: `label:workcenter is:unread`
- Actionable subjects containing: `deploy`, `build`, `fix`, `review`, `test`
- Emails from trusted senders only (configured via Gmail filters)

### Processing
1. Search for unread emails matching the query
2. Extract objective from subject + body
3. Mark as read after processing
4. Create objective with `replyTo: gmail:<messageId>`

### Environment Variables
| Variable | Description |
|---|---|
| `GMAIL_ACCESS_TOKEN` | OAuth2 access token for Gmail API |

### MCP Integration
When running as the supervisor agent:
- `gmail_search_messages` -- Query: `label:workcenter is:unread`
- `gmail_read_message` -- Read full message content
- `gmail_create_draft` -- Draft reply with results (manual send)

---

## Google Calendar

### Calendar to Check
- Default calendar: `primary` (user's main calendar)
- Named calendar: `WorkCenter Tasks` (if created)
- Look-ahead window: 30 minutes

### Event Format
Events trigger objectives when:
- Event summary contains `[auto]` tag (e.g., `[auto] Deploy staging`)
- Event description contains the objective body
- Event is within the next 30 minutes and hasn't been processed

### Environment Variables
| Variable | Description |
|---|---|
| `GCAL_ACCESS_TOKEN` | OAuth2 access token for Calendar API |

### MCP Integration
When running as the supervisor agent:
- `gcal_list_events` -- Check for upcoming events with `[auto]` tag
- `gcal_get_event` -- Read event details for objective body

---

## Git Webhooks

### Forgejo Webhook Setup

1. In the Forgejo repository settings, add a webhook:
   - URL: `http://<workcenter-dashboard>:8080/api/webhook/forgejo`
   - Content type: `application/json`
   - Secret: Set a shared secret (stored in `WEBHOOK_SECRET` env var)
   - Events: Push, Issues, Pull Requests

2. The webhook handler creates objectives from:
   - **Push events**: `"Review and test push to <branch> by <user>: <commit messages>"`
   - **Issue events** (opened): `"Handle issue #<num>: <title> -- <body>"`
   - **Issue comment events**: Only if comment contains `@workcenter`

### GitHub Webhook Setup

1. In the GitHub repository settings, add a webhook:
   - URL: `https://<public-url>/api/webhook/github`
   - Content type: `application/json`
   - Secret: Set a shared secret (stored in `WEBHOOK_SECRET` env var)
   - Events: Push, Issues, Pull Requests

2. The webhook handler creates objectives from:
   - **Push events**: `"Review push to <ref> by <pusher>"`
   - **Issue events** (opened/labeled with `auto`): `"Handle issue #<num>: <title>"`
   - **PR events** (opened): `"Review PR #<num>: <title>"`

### Self-Build Trigger

When the supervisor detects a push to its own repository (matching `workcenter` in
the repo name), it spawns a review agent with the objective:
`"Review and validate changes pushed to <branch>. Run tests, check for regressions, and merge if safe."`

This enables the autonomous self-improvement loop: push changes -> webhook fires ->
supervisor spawns review agent -> agent validates and merges.

### Environment Variables
| Variable | Description | Default |
|---|---|---|
| `WEBHOOK_SECRET` | Shared secret for HMAC signature verification | (none) |

---

## Trigger File Protocol

All webhook handlers write trigger files to `~/.claude/tasks/triggers/`.
The `FileWatcher` in `internal/triggers/filewatcher.go` picks up new files
and submits them as objectives to the orchestrator.

### Trigger File Schema
```json
{
  "id": "20260306-143022",
  "source": "forgejo",
  "title": "Handle issue #42: Fix login page",
  "body": "Full description of the objective...",
  "replyTo": "forgejo:tim/app#42",
  "createdAt": "2026-03-06T14:30:22Z",
  "metadata": {
    "repo": "tim/app",
    "event": "issues",
    "action": "opened"
  }
}
```

This file-based protocol allows any external system to create objectives --
just write a JSON file to the triggers directory.
