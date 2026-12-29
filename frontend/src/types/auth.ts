export interface User {
  id: string
  ir_id: string
  name: string
  email: string
  phone: string
  role: 'admin' | 'upline' | 'ir'
  status: string
  upline_id: string | null
  plans_shown?: number
  drs_hit?: number
  has_password?: boolean
  picture_url?: string | null
  created_at?: string
  updated_at?: string
}

export interface Info {
  id: string
  ir_id: string
  prospect_name: string
  phone?: string | null
  response?: string | null
  status: string
  remarks?: string | null
  created_by: string
  created_at?: string
  updated_at?: string
  owner_name?: string | null
}

// Canonical Info status values (BR-01). Response drives the default; the
// user may manually override to any of these three.
export const INFO_RESPONSE_OPTIONS = ['A', 'AB', 'B', 'BC', 'C'] as const

export const INFO_STATUS_BY_RESPONSE: Record<string, string> = {
  A: 'invite',
  AB: 'invite',
  B: 'preinvite',
  BC: 'reinfo',
  C: 'reinfo',
}

export const INFO_STATUS_LABELS: Record<string, string> = {
  invite: 'Invite',
  preinvite: 'Preinvite',
  reinfo: 'Re Info / Bridging',
}

export const INFO_STATUS_OPTIONS = Object.keys(INFO_STATUS_LABELS)

export const defaultInfoStatusForResponse = (response: string): string =>
  INFO_STATUS_BY_RESPONSE[response] || ''

export interface Invite {
  id: string
  info_id: string
  ir_id: string
  meeting_date?: string | null
  meeting_time?: string | null
  mode: string
  created_at?: string
  updated_at?: string
  owner_name?: string | null
  plan_id?: string | null
}

export interface Plan {
  id: string
  invite_id: string
  ir_id: string
  ul1: string
  ul2: string
  quoted_amount: string
  expected_uvs: number
  pipeline_status?: string
  remarks?: string | null
  created_at?: string
  updated_at?: string
  owner_name?: string | null
  fg_invite?: FGInvite | null
}

// Covers both the brief embedded on Plan (ir_id/owner_name/prospect_name
// absent) and the GET /fg-invites list item (all fields present).
export interface FGInvite {
  id: string
  plan_id: string
  meeting_date: string
  meeting_time?: string | null
  mode: string
  ir_id?: string
  owner_name?: string | null
  prospect_name?: string | null
}

export interface Tokens {
  access_token: string
  refresh_token: string
  token_type: string
}

export interface AuthContextType {
  user: User | null
  isLoading: boolean
  isAuthenticated: boolean
  login: (user: User) => void
  logout: () => void
}
