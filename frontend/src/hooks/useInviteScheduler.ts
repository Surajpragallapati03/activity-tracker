import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import api from '../services/api'
import type { Invite, Info, FGInvite } from '../types/auth'
import type { ScheduledInvite } from '../types/scheduler'

interface ListResponse<T> {
  data: T[]
  total: number
  page: number
  limit: number
}

const fetchAllFGInvites = async (fromDate: string, toDate: string): Promise<FGInvite[]> => {
  const limit = 1000
  let page = 1
  const all: FGInvite[] = []

  while (true) {
    const res = await api.get<ListResponse<FGInvite>>('/fg-invites', {
      params: { start_date: fromDate, end_date: toDate, page, limit },
    })
    const data = res.data.data || []
    all.push(...data)
    if (all.length >= res.data.total || data.length === 0) break
    page += 1
  }

  return all
}

const untimedLastSort = (a: ScheduledInvite, b: ScheduledInvite) => {
  const dateA = new Date(a.meetingDate || 0).getTime()
  const dateB = new Date(b.meetingDate || 0).getTime()
  if (dateA !== dateB) return dateA - dateB

  const timeA = a.meetingTime ? a.meetingTime.split(':').join('') : 'zzz'
  const timeB = b.meetingTime ? b.meetingTime.split(':').join('') : 'zzz'
  return timeA.localeCompare(timeB)
}

export const useInviteScheduler = (fromDate: string, toDate: string) => {

  const { data: invitesData, isLoading: invitesLoading } = useQuery({
    queryKey: ['invites-scheduler'],
    queryFn: async () => {
      const res = await api.get<ListResponse<Invite>>('/invites', {
        params: { page: 1, limit: 1000 },
      })
      return res.data.data || []
    },
  })

  const { data: infosData, isLoading: infosLoading } = useQuery({
    queryKey: ['infos-scheduler'],
    queryFn: async () => {
      const res = await api.get<ListResponse<Info>>('/infos', {
        params: { page: 1, limit: 1000 },
      })
      return res.data.data || []
    },
  })

  const { data: usersData } = useQuery({
    queryKey: ['users-scheduler'],
    queryFn: async () => {
      const res = await api.get<ListResponse<any>>('/users', {
        params: { page: 1, limit: 1000 },
      })
      return res.data.data || []
    },
  })

  const { data: fgInvitesData, isLoading: fgInvitesLoading, error: fgInvitesError } = useQuery({
    queryKey: ['fg-invites-scheduler', fromDate, toDate],
    queryFn: () => fetchAllFGInvites(fromDate, toDate),
  })

  const scheduledInvites = useMemo(() => {
    if (!invitesData || !infosData || !usersData) return []

    const fromDateObj = new Date(fromDate)
    const toDateObj = new Date(toDate)

    const infoMap = new Map<string, Info>(infosData.map((info) => [info.id, info]))
    const userMap = new Map<string, any>(usersData.map((user) => [user.ir_id, user]))

    const invites: ScheduledInvite[] = invitesData
      .filter((invite) => {
        if (!invite.meeting_date) return false
        const meetingDate = new Date(invite.meeting_date)
        return meetingDate >= fromDateObj && meetingDate <= toDateObj
      })
      .map((invite) => {
        const info = infoMap.get(invite.info_id)
        const user = userMap.get(invite.ir_id)
        const prospectName = info?.prospect_name || 'Unknown'
        const irName = user?.name || invite.ir_id

        return {
          key: invite.id,
          irId: invite.ir_id,
          irName,
          prospectName,
          meetingDate: invite.meeting_date || null,
          meetingTime: invite.meeting_time || null,
          mode: invite.mode || null,
          isFeelGood: false,
        } as ScheduledInvite
      })

    const fgInvites: ScheduledInvite[] = (fgInvitesData || []).map((fg) => ({
      key: `fg:${fg.id}`,
      irId: fg.ir_id || '',
      irName: fg.owner_name || fg.ir_id || 'Unknown',
      prospectName: `${fg.prospect_name || 'Unknown'}'s FG`,
      meetingDate: fg.meeting_date,
      meetingTime: fg.meeting_time || null,
      mode: fg.mode,
      isFeelGood: true,
    }))

    return [...invites, ...fgInvites].sort(untimedLastSort)
  }, [invitesData, infosData, usersData, fgInvitesData, fromDate, toDate])

  const validKeys = useMemo(() => {
    return new Set(scheduledInvites.map((si) => si.key))
  }, [scheduledInvites])

  return {
    scheduledInvites,
    validKeys,
    isLoading: invitesLoading || infosLoading || fgInvitesLoading,
    fgInvitesLoading,
    fgInvitesError,
  }
}
