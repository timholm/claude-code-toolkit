import { useTeam } from '@/hooks/useTeams'
import { useUI } from '@/store/app'
import { StatusBadge } from './StatusBadge'
import { Plus, Zap, Trash2 } from 'lucide-react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'

export function TeamView() {
  const selectedTeam = useUI((state) => state.selectedTeam)
  const setShowSpawnModal = useUI((state) => state.setShowSpawnModal)
  const setShowTaskModal = useUI((state) => state.setShowTaskModal)

  if (!selectedTeam) {
    return (
      <div className="flex items-center justify-center h-full text-text-tertiary">
        <div className="text-center">
          <p className="text-lg mb-4">Select a team to view details</p>
          <button
            onClick={() => setShowSpawnModal(true)}
            className="btn btn-primary"
          >
            <Plus className="w-4 h-4" />
            Create Team
          </button>
        </div>
      </div>
    )
  }

  return <TeamDetails teamName={selectedTeam} />
}

function TeamDetails({ teamName }: { teamName: string }) {
  const { data: team, isLoading } = useTeam(teamName)
  const queryClient = useQueryClient()
  const setShowSpawnModal = useUI((state) => state.setShowSpawnModal)
  const setShowTaskModal = useUI((state) => state.setShowTaskModal)

  const killAgentMutation = useMutation({
    mutationFn: (agent: string) => api.killAgent(teamName, agent),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['team', teamName] })
    },
  })

  const nudgeAgentMutation = useMutation({
    mutationFn: (agent: string) => api.nudgeAgent(teamName, agent, 'Keep working!'),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['team', teamName] })
    },
  })

  if (isLoading) {
    return <div className="p-6 text-text-secondary">Loading...</div>
  }

  if (!team) {
    return <div className="p-6 text-status-blocked">Team not found</div>
  }

  return (
    <div className="space-y-6 p-6">
      {/* Team Header */}
      <div className="flex items-start justify-between">
        <div>
          <h2 className="text-2xl font-bold font-mono-alt tracking-tighter uppercase">{teamName}</h2>
          <p className="text-text-secondary text-sm mt-1">
            Created {new Date(team.createdAt).toLocaleDateString()}
          </p>
        </div>
        <button
          onClick={() => setShowSpawnModal(true)}
          className="btn btn-primary"
        >
          <Plus className="w-4 h-4" />
          Spawn Agent
        </button>
      </div>

      {/* Members */}
      <div className="card p-4">
        <h3 className="text-sm font-semibold text-text-secondary uppercase tracking-wide mb-4">
          Team Members
        </h3>
        <div className="space-y-2">
          {team.members.map((member) => (
            <div
              key={member.name}
              className="flex items-center justify-between p-3 bg-surface-alt rounded border border-border"
            >
              <div className="flex-1">
                <div className="font-mono text-sm">{member.name}</div>
                {member.currentTask && (
                  <div className="text-xs text-text-tertiary mt-1">
                    Working on: {member.currentTask}
                  </div>
                )}
              </div>
              <div className="flex items-center gap-2">
                <StatusBadge status={member.status} />
                <button
                  onClick={() => nudgeAgentMutation.mutate(member.name)}
                  className="btn-icon"
                  title="Nudge agent"
                >
                  <Zap className="w-4 h-4 text-status-working" />
                </button>
                <button
                  onClick={() => killAgentMutation.mutate(member.name)}
                  className="btn-icon"
                  title="Kill agent"
                >
                  <Trash2 className="w-4 h-4 text-accent-danger" />
                </button>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Tasks */}
      <div className="card p-4">
        <div className="flex items-center justify-between mb-4">
          <h3 className="text-sm font-semibold text-text-secondary uppercase tracking-wide">
            Tasks
          </h3>
          <button
            onClick={() => setShowTaskModal(true)}
            className="btn-icon"
            title="Create task"
          >
            <Plus className="w-4 h-4" />
          </button>
        </div>

        {team.tasks && team.tasks.length > 0 ? (
          <div className="space-y-2">
            {team.tasks.map((task) => (
              <div
                key={task.id}
                className="p-3 bg-surface-alt rounded border border-border text-sm"
              >
                <div className="flex items-start justify-between gap-3 mb-1">
                  <div className="font-mono flex-1">{task.subject}</div>
                  <StatusBadge status={task.status} icon={false} />
                </div>
                {task.owner && (
                  <div className="text-xs text-text-tertiary">
                    Assigned to: {task.owner}
                  </div>
                )}
              </div>
            ))}
          </div>
        ) : (
          <div className="text-center py-6 text-text-tertiary text-sm">
            No tasks yet
          </div>
        )}
      </div>
    </div>
  )
}
