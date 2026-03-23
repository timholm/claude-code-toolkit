import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { useData } from '@/store/app'
import { useEffect } from 'react'

export function useTeams() {
  const setTeams = useData((state) => state.setTeams)

  const query = useQuery({
    queryKey: ['teams'],
    queryFn: () => api.getTeams(),
  })

  // Update store when data changes
  useEffect(() => {
    if (query.data) {
      setTeams(query.data)
    }
  }, [query.data, setTeams])

  return query
}

export function useTeam(name: string) {
  const updateTeam = useData((state) => state.updateTeam)

  const query = useQuery({
    queryKey: ['team', name],
    queryFn: () => api.getTeam(name),
    enabled: !!name,
  })

  // Update store when data changes
  useEffect(() => {
    if (query.data) {
      updateTeam(query.data)
    }
  }, [query.data, updateTeam])

  return query
}
