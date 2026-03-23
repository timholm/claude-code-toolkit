import { useTeams } from '@/hooks/useTeams'
import { useData, useUI } from '@/store/app'
import { Plus } from 'lucide-react'

export function Sidebar() {
  const { data: teams = [] } = useTeams()
  const selectedTeam = useUI((state) => state.selectedTeam)
  const setSelectedTeam = useUI((state) => state.setSelectedTeam)
  const sidebarOpen = useUI((state) => state.sidebarOpen)
  const setShowSpawnModal = useUI((state) => state.setShowSpawnModal)

  if (!sidebarOpen) return null

  return (
    <aside className="fixed left-0 top-14 bottom-0 w-64 bg-surface border-r border-border overflow-y-auto z-30">
      <div className="p-4 space-y-4">
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold text-text-secondary uppercase tracking-wide">Teams</h2>
          <button
            onClick={() => setShowSpawnModal(true)}
            className="btn-icon"
            title="Create new team"
          >
            <Plus className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-1">
          {teams.map((team) => (
            <button
              key={team.name}
              onClick={() => setSelectedTeam(team.name)}
              className={`w-full text-left px-3 py-2 text-sm rounded transition-colors ${
                selectedTeam === team.name
                  ? 'bg-surface-alt border-l-2 border-accent-primary text-accent-primary'
                  : 'text-text hover:bg-surface-alt'
              }`}
            >
              <div className="font-mono text-xs font-semibold">{team.name}</div>
              <div className="text-text-secondary text-xs mt-1">
                {team.members.length} member{team.members.length !== 1 ? 's' : ''}
              </div>
            </button>
          ))}
        </div>

        {teams.length === 0 && (
          <div className="text-center py-8 text-text-tertiary text-sm">
            <p>No teams yet</p>
            <button
              onClick={() => setShowSpawnModal(true)}
              className="text-accent-primary hover:underline text-xs mt-2"
            >
              Create one
            </button>
          </div>
        )}
      </div>
    </aside>
  )
}
