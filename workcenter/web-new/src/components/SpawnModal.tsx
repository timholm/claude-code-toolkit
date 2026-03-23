import { useUI, useData } from '@/store/app'
import { useState } from 'react'
import { api } from '@/lib/api'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { X } from 'lucide-react'

const MODELS = [
  'claude-opus-4-6',
  'claude-sonnet-4-6',
  'claude-haiku-4-5-20251001',
]

export function SpawnModal() {
  const showSpawnModal = useUI((state) => state.showSpawnModal)
  const setShowSpawnModal = useUI((state) => state.setShowSpawnModal)
  const selectedTeam = useUI((state) => state.selectedTeam)
  const queryClient = useQueryClient()

  const [role, setRole] = useState('')
  const [model, setModel] = useState(MODELS[0])

  const spawnMutation = useMutation({
    mutationFn: () => {
      if (!selectedTeam) throw new Error('No team selected')
      return api.spawnAgent(selectedTeam, role, model)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['team', selectedTeam] })
      setRole('')
      setShowSpawnModal(false)
    },
  })

  if (!showSpawnModal) return null

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (role.trim()) {
      spawnMutation.mutate()
    }
  }

  return (
    <div className="fixed inset-0 bg-black/70 z-50 flex items-center justify-center">
      <div className="bg-surface border border-border rounded-lg w-full max-w-md p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-bold">Spawn Agent</h2>
          <button
            onClick={() => setShowSpawnModal(false)}
            className="btn-icon"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-semibold text-text-secondary mb-2">
              Team
            </label>
            <div className="input bg-surface-alt cursor-not-allowed text-text-tertiary">
              {selectedTeam || 'None selected'}
            </div>
          </div>

          <div>
            <label className="block text-sm font-semibold text-text-secondary mb-2">
              Role
            </label>
            <input
              type="text"
              value={role}
              onChange={(e) => setRole(e.target.value)}
              placeholder="e.g. architect, reviewer, debugger"
              className="input w-full"
              autoFocus
            />
          </div>

          <div>
            <label className="block text-sm font-semibold text-text-secondary mb-2">
              Model
            </label>
            <select value={model} onChange={(e) => setModel(e.target.value)} className="input w-full">
              {MODELS.map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
            </select>
          </div>

          <div className="flex gap-2 justify-end pt-4">
            <button
              type="button"
              onClick={() => setShowSpawnModal(false)}
              className="btn btn-secondary"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={!role.trim() || spawnMutation.isPending}
              className="btn btn-primary disabled:opacity-50"
            >
              {spawnMutation.isPending ? 'Spawning...' : 'Spawn'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
