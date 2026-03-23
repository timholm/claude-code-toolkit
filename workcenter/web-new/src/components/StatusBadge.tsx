import { getStatusBadgeClass } from '@/lib/utils'
import { Dot } from 'lucide-react'

interface StatusBadgeProps {
  status: string
  icon?: boolean
  className?: string
}

export function StatusBadge({ status, icon = true, className = '' }: StatusBadgeProps) {
  return (
    <span className={`${getStatusBadgeClass(status)} ${className}`}>
      {icon && <Dot className="w-3 h-3" />}
      <span className="capitalize">{status.replace(/_/g, ' ')}</span>
    </span>
  )
}
