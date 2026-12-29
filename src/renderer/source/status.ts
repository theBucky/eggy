import type { BadgeVariant } from '$primitives/ui/badge'

export type Status =
  | 'unknown'
  | 'checking'
  | 'check-failed'
  | 'current'
  | 'outdated'
  | 'diverged'
  | 'queued'
  | 'upgrading'
  | 'upgrade-failed'
  | 'upgraded'

export type StatusBadge = { label: string; variant: BadgeVariant }

export type Action = { status: 'action'; label: string; run?: () => Promise<void> }

export type Step = Action | { status: 'queued' | 'running' | 'done'; label: string }
