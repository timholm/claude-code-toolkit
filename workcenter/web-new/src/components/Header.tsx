import { useData, useUI } from '@/store/app'
import { Settings, Menu, X, Wifi } from 'lucide-react'
import { UptimeIndicator } from './UptimeIndicator'

export function Header() {
  const isConnected = useData((state) => state.isConnected)
  const sidebarOpen = useUI((state) => state.sidebarOpen)
  const setSidebarOpen = useUI((state) => state.setSidebarOpen)

  return (
    <header className="fixed top-0 left-0 right-0 bg-surface border-b border-border h-14 z-40 flex items-center justify-between px-4 gap-4">
      <div className="flex items-center gap-4">
        <button
          onClick={() => setSidebarOpen(!sidebarOpen)}
          className="btn-icon"
          aria-label={sidebarOpen ? 'Hide sidebar' : 'Show sidebar'}
        >
          {sidebarOpen ? <X className="w-4 h-4" /> : <Menu className="w-4 h-4" />}
        </button>

        <h1 className="text-xl font-bold font-mono-alt tracking-tighter">
          WORKCENTER
        </h1>
      </div>

      <div className="flex items-center gap-4">
        <UptimeIndicator />

        <div className="flex items-center gap-2 text-xs text-text-secondary">
          <Wifi className={`w-4 h-4 ${isConnected ? 'text-status-active' : 'text-status-blocked'}`} />
          <span>{isConnected ? 'Connected' : 'Disconnected'}</span>
        </div>

        <button className="btn-icon" aria-label="Settings">
          <Settings className="w-4 h-4" />
        </button>
      </div>
    </header>
  )
}
