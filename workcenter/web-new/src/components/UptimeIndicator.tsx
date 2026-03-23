import { useState } from 'react'
import { useUptime, UptimeStatus } from '@/hooks/useUptime'
import { UptimePanel } from './UptimePanel'

const dotColors: Record<UptimeStatus, string> = {
  loading: 'bg-text-tertiary animate-pulse',
  up: 'bg-status-active shadow-[0_0_8px_rgba(0,255,136,0.5)]',
  down: 'bg-status-blocked shadow-[0_0_8px_rgba(255,51,102,0.5)] animate-status-blink',
  degraded: 'bg-status-working shadow-[0_0_8px_rgba(255,149,0,0.4)]',
  unreachable: 'bg-status-blocked shadow-[0_0_8px_rgba(255,51,102,0.5)]',
}

export function UptimeIndicator() {
  const { data, isLoading } = useUptime()
  const [panelOpen, setPanelOpen] = useState(false)

  const status = isLoading ? 'loading' : (data?.status ?? 'loading')
  const summary = isLoading ? 'checking...' : (data?.summary ?? 'checking...')

  return (
    <>
      <button
        onClick={() => setPanelOpen(true)}
        className="flex items-center gap-2 px-3 py-1.5 text-xs text-text-secondary bg-surface border border-border rounded-md hover:border-border-light transition-colors"
        title="Uptime status"
      >
        <span className={`w-2.5 h-2.5 rounded-full ${dotColors[status]}`} />
        <span className="uppercase tracking-wider font-medium">Uptime</span>
        <span className="text-accent-secondary">{summary}</span>
      </button>

      <UptimePanel open={panelOpen} onClose={() => setPanelOpen(false)} />
    </>
  )
}
