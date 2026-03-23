// API client for communicating with WorkCenter backend

export interface Team {
  name: string
  members: TeamMember[]
  tasks: Task[]
  createdAt: string
}

export interface TeamMember {
  name: string
  status: 'idle' | 'working' | 'waiting' | 'done'
  currentTask?: string
}

export interface Task {
  id: string
  team: string
  subject: string
  status: 'pending' | 'in_progress' | 'completed' | 'blocked'
  owner?: string
  blockedBy?: string[]
  blocks?: string[]
  createdAt?: string
  updatedAt?: string
}

export interface Message {
  id?: string
  from: string
  to: string
  body: string
  ts: string
  team: string
}

export interface AgentStatus {
  agent: string
  team: string
  state: 'idle' | 'working' | 'waiting' | 'done'
  currentTask?: string
  lastUpdate?: string
}

export interface Event {
  type: 'team_update' | 'task_update' | 'message' | 'agent_status'
  team: string
  [key: string]: any
}

class WorkCenterAPI {
  private baseUrl = '/api/v1'

  async getTeams(): Promise<Team[]> {
    const response = await fetch(`${this.baseUrl}/teams`)
    if (!response.ok) throw new Error('Failed to fetch teams')
    return response.json()
  }

  async getTeam(name: string): Promise<Team> {
    const response = await fetch(`${this.baseUrl}/teams/${name}`)
    if (!response.ok) throw new Error(`Failed to fetch team ${name}`)
    return response.json()
  }

  async getTasks(team: string): Promise<Task[]> {
    const response = await fetch(`${this.baseUrl}/teams/${team}/tasks`)
    if (!response.ok) throw new Error(`Failed to fetch tasks for ${team}`)
    return response.json()
  }

  async spawnAgent(team: string, role: string, model?: string): Promise<{ agent: string }> {
    const response = await fetch(`${this.baseUrl}/spawn`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ team, role, model }),
    })
    if (!response.ok) throw new Error('Failed to spawn agent')
    return response.json()
  }

  async killAgent(team: string, agent: string): Promise<void> {
    const response = await fetch(`${this.baseUrl}/agent`, {
      method: 'DELETE',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ team, agent }),
    })
    if (!response.ok) throw new Error('Failed to kill agent')
  }

  async nudgeAgent(team: string, agent: string, message: string): Promise<void> {
    const response = await fetch(`${this.baseUrl}/nudge`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ team, agent, message }),
    })
    if (!response.ok) throw new Error('Failed to nudge agent')
  }

  async createTask(team: string, subject: string, owner?: string): Promise<Task> {
    const response = await fetch(`${this.baseUrl}/tasks`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ team, subject, owner }),
    })
    if (!response.ok) throw new Error('Failed to create task')
    return response.json()
  }

  async updateTaskStatus(team: string, taskId: string, status: Task['status']): Promise<void> {
    const response = await fetch(`${this.baseUrl}/tasks/${taskId}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ status }),
    })
    if (!response.ok) throw new Error('Failed to update task')
  }

  subscribeToEvents(callback: (event: Event) => void): () => void {
    let ws: WebSocket | null = null
    let reconnectTimeout: NodeJS.Timeout | null = null

    const connect = () => {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const url = `${protocol}//${window.location.host}/ws`

      ws = new WebSocket(url)

      ws.onopen = () => {
        console.log('WebSocket connected')
        if (reconnectTimeout) clearTimeout(reconnectTimeout)
      }

      ws.onmessage = (e) => {
        try {
          const event = JSON.parse(e.data)
          callback(event)
        } catch (err) {
          console.error('Failed to parse event', err)
        }
      }

      ws.onerror = (err) => {
        console.error('WebSocket error', err)
      }

      ws.onclose = () => {
        console.log('WebSocket disconnected, reconnecting...')
        // Exponential backoff reconnect
        reconnectTimeout = setTimeout(connect, 3000 + Math.random() * 2000)
      }
    }

    connect()

    return () => {
      if (ws) ws.close()
      if (reconnectTimeout) clearTimeout(reconnectTimeout)
    }
  }

  async getUptimeHealth(): Promise<{ reachable: boolean; statusCode?: number; error?: string }> {
    const response = await fetch(`${this.baseUrl}/uptime/health`)
    return response.json()
  }

  async getUptimeStatusPage(slug = 'default'): Promise<{
    heartbeatList: Record<string, Array<{ status: number; ping: number; monitorName?: string }>>
    uptimeList: Record<string, number>
  }> {
    const response = await fetch(`${this.baseUrl}/uptime/status-page/${slug}`)
    if (!response.ok) throw new Error('Failed to fetch status page')
    return response.json()
  }
}

export interface UptimeMonitor {
  id: string
  name: string
  status: number // 1=up, 0=down, 2=pending
  ping: number | null
  uptime: number | null // 0-1 ratio
}

export const api = new WorkCenterAPI()
