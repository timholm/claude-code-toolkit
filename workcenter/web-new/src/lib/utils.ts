import { type ClassValue, clsx } from 'clsx'
import { twMerge } from 'tailwind-merge'

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatTime(date: Date | string): string {
  const d = typeof date === 'string' ? new Date(date) : date
  return d.toLocaleTimeString('en-US', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  })
}

export function formatTimeAgo(date: Date | string): string {
  const d = typeof date === 'string' ? new Date(date) : date
  const now = new Date()
  const seconds = Math.floor((now.getTime() - d.getTime()) / 1000)

  if (seconds < 60) return `${seconds}s ago`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return `${days}d ago`
}

export function getStatusColor(status: string): string {
  switch (status) {
    case 'active':
    case 'done':
      return 'text-status-active'
    case 'idle':
      return 'text-status-idle'
    case 'working':
      return 'text-status-working'
    case 'blocked':
      return 'text-status-blocked'
    case 'pending':
      return 'text-text-tertiary'
    case 'in_progress':
      return 'text-status-working'
    case 'completed':
      return 'text-status-done'
    default:
      return 'text-text'
  }
}

export function getStatusBadgeClass(status: string): string {
  switch (status) {
    case 'active':
    case 'done':
      return 'status-badge active'
    case 'idle':
      return 'status-badge idle'
    case 'working':
      return 'status-badge working'
    case 'blocked':
      return 'status-badge blocked'
    case 'pending':
      return 'status-badge'
    case 'in_progress':
      return 'status-badge working'
    case 'completed':
      return 'status-badge done'
    default:
      return 'status-badge'
  }
}

export function truncate(str: string, length: number): string {
  return str.length > length ? str.slice(0, length) + '…' : str
}
