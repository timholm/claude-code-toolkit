import { useEvents } from '@/hooks/useEvents'
import { useTeams } from '@/hooks/useTeams'
import { useUI } from '@/store/app'
import { Header } from './components/Header'
import { Sidebar } from './components/Sidebar'
import { TeamView } from './components/TeamView'
import { SpawnModal } from './components/SpawnModal'

export default function App() {
  // Initialize WebSocket event stream
  useEvents()

  // Load teams on mount
  useTeams()

  const sidebarOpen = useUI((state) => state.sidebarOpen)

  return (
    <div className="h-screen bg-canvas text-text overflow-hidden">
      <Header />

      <div className="flex h-[calc(100vh-3.5rem)] pt-14">
        <Sidebar />

        <main className={`flex-1 overflow-y-auto transition-all ${sidebarOpen ? 'ml-64' : 'ml-0'}`}>
          <TeamView />
        </main>
      </div>

      <SpawnModal />
    </div>
  )
}
