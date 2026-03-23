import { create } from 'zustand'
import { Team, Task, Message, AgentStatus } from '@/lib/api'

interface UIState {
  selectedTeam: string | null
  setSelectedTeam: (team: string | null) => void

  selectedTask: string | null
  setSelectedTask: (task: string | null) => void

  showSpawnModal: boolean
  setShowSpawnModal: (show: boolean) => void

  showTaskModal: boolean
  setShowTaskModal: (show: boolean) => void

  sidebarOpen: boolean
  setSidebarOpen: (open: boolean) => void
}

interface DataState {
  teams: Team[]
  setTeams: (teams: Team[]) => void
  updateTeam: (team: Team) => void

  tasks: { [teamName: string]: Task[] }
  setTasks: (team: string, tasks: Task[]) => void
  updateTask: (team: string, task: Task) => void

  messages: Message[]
  addMessage: (msg: Message) => void
  clearMessages: () => void

  agentStatuses: { [teamName: string]: { [agentName: string]: AgentStatus } }
  updateAgentStatus: (team: string, agent: string, status: AgentStatus) => void

  isConnected: boolean
  setConnected: (connected: boolean) => void
}

export const useUI = create<UIState>((set) => ({
  selectedTeam: null,
  setSelectedTeam: (team) => set({ selectedTeam: team }),

  selectedTask: null,
  setSelectedTask: (task) => set({ selectedTask: task }),

  showSpawnModal: false,
  setShowSpawnModal: (show) => set({ showSpawnModal: show }),

  showTaskModal: false,
  setShowTaskModal: (show) => set({ showTaskModal: show }),

  sidebarOpen: true,
  setSidebarOpen: (open) => set({ sidebarOpen: open }),
}))

export const useData = create<DataState>((set) => ({
  teams: [],
  setTeams: (teams) => set({ teams }),
  updateTeam: (team) =>
    set((state) => ({
      teams: state.teams.map((t) => (t.name === team.name ? team : t)),
    })),

  tasks: {},
  setTasks: (team, tasks) =>
    set((state) => ({
      tasks: { ...state.tasks, [team]: tasks },
    })),
  updateTask: (team, task) =>
    set((state) => ({
      tasks: {
        ...state.tasks,
        [team]: (state.tasks[team] || []).map((t) => (t.id === task.id ? task : t)),
      },
    })),

  messages: [],
  addMessage: (msg) =>
    set((state) => ({
      messages: [...state.messages.slice(-99), msg],
    })),
  clearMessages: () => set({ messages: [] }),

  agentStatuses: {},
  updateAgentStatus: (team, agent, status) =>
    set((state) => ({
      agentStatuses: {
        ...state.agentStatuses,
        [team]: {
          ...state.agentStatuses[team],
          [agent]: status,
        },
      },
    })),

  isConnected: false,
  setConnected: (connected) => set({ isConnected: connected }),
}))
