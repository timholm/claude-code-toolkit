import { useQuery } from '@tanstack/react-query'
import { api, UptimeMonitor } from '@/lib/api'

export type UptimeStatus = 'loading' | 'up' | 'down' | 'degraded' | 'unreachable'

interface UptimeData {
  status: UptimeStatus
  monitors: UptimeMonitor[]
  summary: string
  counts: { up: number; down: number; pending: number }
}

async function fetchUptime(): Promise<UptimeData> {
  const health = await api.getUptimeHealth()

  if (!health.reachable) {
    return { status: 'unreachable', monitors: [], summary: 'unreachable', counts: { up: 0, down: 0, pending: 0 } }
  }

  let monitors: UptimeMonitor[] = []
  try {
    const data = await api.getUptimeStatusPage('default')
    const heartbeatList = data.heartbeatList || {}
    const uptimeList = data.uptimeList || {}

    monitors = Object.keys(heartbeatList).map((id) => {
      const beats = heartbeatList[id]
      const latest = beats?.length > 0 ? beats[beats.length - 1] : null
      const uptime24 = uptimeList[`${id}_24`]
      return {
        id,
        name: latest?.monitorName || `Monitor ${id}`,
        status: latest?.status ?? 2,
        ping: latest?.ping ?? null,
        uptime: uptime24 != null ? uptime24 / 100 : null,
      }
    })
  } catch {
    // No status page configured — service is still reachable
  }

  const up = monitors.filter((m) => m.status === 1).length
  const down = monitors.filter((m) => m.status === 0).length
  const pending = monitors.length - up - down

  let status: UptimeStatus = 'up'
  let summary = 'online'
  if (monitors.length > 0) {
    if (down > 0) {
      status = 'down'
      summary = `${down} down`
    } else if (up === monitors.length) {
      status = 'up'
      summary = `${monitors.length} up`
    } else {
      status = 'degraded'
      summary = 'degraded'
    }
  }

  return { status, monitors, summary, counts: { up, down, pending } }
}

export function useUptime() {
  return useQuery({
    queryKey: ['uptime'],
    queryFn: fetchUptime,
    refetchInterval: 30000,
    staleTime: 15000,
  })
}
