import { useEffect, useCallback } from 'react'
import { api, Event } from '@/lib/api'
import { useData } from '@/store/app'
import { useQueryClient } from '@tanstack/react-query'

export function useEvents() {
  const updateTeam = useData((state) => state.updateTeam)
  const updateTask = useData((state) => state.updateTask)
  const addMessage = useData((state) => state.addMessage)
  const updateAgentStatus = useData((state) => state.updateAgentStatus)
  const setConnected = useData((state) => state.setConnected)
  const queryClient = useQueryClient()

  const handleEvent = useCallback(
    (event: Event) => {
      switch (event.type) {
        case 'team_update':
          updateTeam(event)
          queryClient.invalidateQueries({ queryKey: ['teams'] })
          break
        case 'task_update':
          updateTask(event.team, event)
          queryClient.invalidateQueries({ queryKey: ['tasks', event.team] })
          break
        case 'message':
          addMessage(event)
          break
        case 'agent_status':
          updateAgentStatus(event.team, event.agent, event)
          break
      }
    },
    [updateTeam, updateTask, addMessage, updateAgentStatus, queryClient],
  )

  useEffect(() => {
    setConnected(true)

    const unsubscribe = api.subscribeToEvents((event) => {
      handleEvent(event)
    })

    return () => {
      unsubscribe()
      setConnected(false)
    }
  }, [handleEvent, setConnected])
}
