export interface ScheduledInvite {
  // invite.id for regular invites, `fg:<uuid>` for FG Invites — the two
  // namespaces never collide, so this also doubles as the UL2 assignment key.
  key: string
  irId: string
  irName: string
  prospectName: string
  meetingDate: string | null
  meetingTime: string | null
  mode: string | null
  isFeelGood: boolean
}

export interface SchedulerCache {
  ul2List: string[]
  assignments: Record<string, string[]>
}

export interface TelegramEntry {
  irName: string
  prospectName: string
  time: string | null
  isVirtual: boolean
  ul2Assignment: string
}

export interface TelegramGroup {
  date: string
  ul2Entries: Record<string, TelegramEntry[]>
}
