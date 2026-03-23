import { useState, useEffect } from 'react'
import { X, ExternalLink, Activity, LayoutDashboard } from 'lucide-react'
import { useUptime } from '@/hooks/useUptime'
import { UptimeMonitor } from '@/lib/api'

const UPTIME_KUMA_URL = 'https://uptime.holm.chat'

interface Props {
  open: boolean
  onClose: () => void
}

export function UptimePanel({ open, onClose }: Props) {
  const { data, refetch } = useUptime()
  const [tab, setTab] = useState<'monitors' | 'dashboard'>('monitors')

  useEffect(() => {
    if (open) refetch()
  }, [open, refetch])

  useEffect(() => {
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && open) onClose()
    }
    document.addEventListener('keydown', handleKey)
    return () => document.removeEventListener('keydown', handleKey)
  }, [open, onClose])

  return (
    <>
      {/* Backdrop */}
      <div
        className={`fixed inset-0 z-[60] bg-black/30 transition-opacity ${open ? 'opacity-100 pointer-events-auto' : 'opacity-0 pointer-events-none'}`}
        onClick={onClose}
      />

      {/* Panel */}
      <div
        className={`fixed top-0 bottom-0 right-0 w-[420px] z-[61] bg-surface border-l border-border shadow-2xl flex flex-col transition-transform duration-300 ease-out ${open ? 'translate-x-0' : 'translate-x-full'}`}
      >
        {/* Header */}
        <div className="flex items-center justify-between px-5 py-4 border-b border-border">
          <h3 className="text-lg font-semibold flex items-center gap-2">
            <Activity className="w-4 h-4 text-accent-primary" />
            Uptime Kuma
          </h3>
          <div className="flex items-center gap-2">
            <a
              href={UPTIME_KUMA_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center gap-1 px-2 py-1 text-xs text-accent-secondary border border-border rounded hover:border-accent-secondary transition-colors"
            >
              <ExternalLink className="w-3 h-3" />
              Open
            </a>
            <button onClick={onClose} className="btn-icon">
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        {/* Tabs */}
        <div className="flex border-b border-border">
          <button
            onClick={() => setTab('monitors')}
            className={`flex-1 flex items-center justify-center gap-2 py-3 text-xs uppercase tracking-wider border-b-2 transition-colors ${
              tab === 'monitors'
                ? 'text-accent-primary border-accent-primary'
                : 'text-text-secondary border-transparent hover:text-text'
            }`}
          >
            <Activity className="w-3.5 h-3.5" />
            Monitors
          </button>
          <button
            onClick={() => setTab('dashboard')}
            className={`flex-1 flex items-center justify-center gap-2 py-3 text-xs uppercase tracking-wider border-b-2 transition-colors ${
              tab === 'dashboard'
                ? 'text-accent-primary border-accent-primary'
                : 'text-text-secondary border-transparent hover:text-text'
            }`}
          >
            <LayoutDashboard className="w-3.5 h-3.5" />
            Dashboard
          </button>
        </div>

        {/* Content */}
        {tab === 'monitors' && (
          <div className="flex-1 overflow-y-auto p-5">
            {/* Overview counters */}
            <div className="grid grid-cols-3 gap-3 mb-5">
              <StatCard value={data?.counts.up ?? 0} label="Up" color="text-status-active" />
              <StatCard value={data?.counts.down ?? 0} label="Down" color="text-status-blocked" />
              <StatCard value={data?.counts.pending ?? 0} label="Pending" color="text-status-working" />
            </div>

            {/* Monitor list */}
            {data?.monitors && data.monitors.length > 0 ? (
              <div className="space-y-2">
                {data.monitors.map((m) => (
                  <MonitorRow key={m.id} monitor={m} />
                ))}
              </div>
            ) : (
              <div className="text-center py-10 text-text-tertiary text-sm">
                <p>No monitors configured yet.</p>
                <a
                  href={UPTIME_KUMA_URL}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-accent-primary hover:underline text-xs mt-2 inline-block"
                >
                  Set up monitors in Uptime Kuma
                </a>
              </div>
            )}
          </div>
        )}

        {tab === 'dashboard' && (
          <div className="flex-1 min-h-0">
            <iframe
              src={open && tab === 'dashboard' ? UPTIME_KUMA_URL : undefined}
              className="w-full h-full border-none"
              title="Uptime Kuma Dashboard"
            />
          </div>
        )}
      </div>
    </>
  )
}

function StatCard({ value, label, color }: { value: number; label: string; color: string }) {
  return (
    <div className="bg-surface-alt border border-border rounded-lg p-3 text-center">
      <div className={`text-xl font-semibold ${color}`}>{value}</div>
      <div className="text-[10px] text-text-tertiary uppercase mt-1">{label}</div>
    </div>
  )
}

function MonitorRow({ monitor }: { monitor: UptimeMonitor }) {
  const statusClass = monitor.status === 1 ? 'bg-status-active' : monitor.status === 0 ? 'bg-status-blocked' : 'bg-status-working'
  const statusText = monitor.status === 1 ? 'Up' : monitor.status === 0 ? 'Down' : 'Pending'
  const uptimePct = monitor.uptime != null ? `${(monitor.uptime * 100).toFixed(1)}%` : '--'
  const uptimeColor = monitor.status === 1 ? 'text-status-active' : monitor.status === 0 ? 'text-status-blocked' : 'text-status-working'

  return (
    <div className="flex items-center gap-3 px-3 py-2.5 bg-surface-alt border border-border rounded-md hover:border-border-light transition-colors">
      <span className={`w-2 h-2 rounded-full flex-shrink-0 ${statusClass}`} />
      <div className="flex-1 min-w-0">
        <div className="text-sm text-text truncate">{monitor.name}</div>
        <div className="text-[10px] text-text-tertiary">
          {statusText}
          {monitor.ping != null && <> &middot; {monitor.ping}ms</>}
        </div>
      </div>
      <div className={`text-xs font-medium flex-shrink-0 ${uptimeColor}`}>{uptimePct}</div>
    </div>
  )
}
