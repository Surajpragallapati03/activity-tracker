import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useAuth } from '../hooks/useAuth'
import { DashboardLayout } from '../layouts/DashboardLayout'
import api from '../services/api'
import type { User } from '../types/auth'
import { Loader2, Edit2, Users, TrendingUp, Target, Clock, FileText, Calendar, ChevronRight } from 'lucide-react'
import { getErrorMessage } from '../services/errors'

const quickActions = [
  { href: '/daily-updates', label: 'Daily Updates', description: 'Log today\'s activities', icon: Clock },
  { href: '/infos', label: 'Infos', description: 'Manage prospect information', icon: FileText },
  { href: '/invites', label: 'Invites', description: 'Manage prospect invites', icon: Calendar },
  { href: '/pipeline-updates', label: 'Pipeline Updates', description: 'View pipeline metrics', icon: TrendingUp },
]

interface ListResponse {
  data: User[]
  total: number
}

export const Dashboard = () => {
  const { user } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [isEditOpen, setIsEditOpen] = useState(false)

  const { data: currentUserProfile, isLoading: isLoadingProfile } = useQuery({
    queryKey: ['users', user?.id],
    queryFn: async () => {
      if (!user?.id) return null
      const res = await api.get<User>(`/users/${user.id}`)
      return res.data
    },
    enabled: !!user?.id,
  })

  const { data: usersData, isLoading } = useQuery({
    queryKey: ['users', 'summary', 'active'],
    queryFn: async () => {
      const res = await api.get<ListResponse>('/users', {
        params: { page: 1, limit: 1, status: 'active' },
      })
      return res.data
    },
  })

  const totalUsers = usersData?.total ?? 0
  const displayUser = currentUserProfile || user

  return (
    <DashboardLayout
      onProfileClick={() => setIsEditOpen(true)}
    >
      <div className="space-y-8">
        <div>
          <h2 className="text-3xl font-bold text-slate-900 dark:text-white">Welcome, {user?.name}!</h2>
          <p className="mt-1 text-slate-600 dark:text-slate-400">Here's an overview of your account.</p>
        </div>

        <div className="grid grid-cols-2 lg:grid-cols-3 gap-3 sm:gap-4">
          <div className="card">
            <div className="card-content space-y-3">
              <div className="w-10 h-10 rounded-lg bg-blue-100 dark:bg-blue-950 text-blue-600 dark:text-blue-400 flex items-center justify-center">
                <Users size={20} />
              </div>
              <h3 className="text-sm font-medium text-slate-600 dark:text-slate-400">System Count</h3>
              {isLoading ? (
                <Loader2 size={24} className="animate-spin text-slate-400" />
              ) : (
                <p className="text-3xl sm:text-4xl font-bold text-slate-900 dark:text-white">{totalUsers}</p>
              )}
            </div>
          </div>

          <div className="card">
            <div className="card-content space-y-3">
              <div className="w-10 h-10 rounded-lg bg-purple-100 dark:bg-purple-950 text-purple-600 dark:text-purple-400 flex items-center justify-center">
                <TrendingUp size={20} />
              </div>
              <h3 className="text-sm font-medium text-slate-600 dark:text-slate-400">Plans Shown</h3>
              {isLoadingProfile ? (
                <Loader2 size={24} className="animate-spin text-slate-400" />
              ) : (
                <p className="text-3xl sm:text-4xl font-bold text-slate-900 dark:text-white">{displayUser?.plans_shown ?? 0}</p>
              )}
            </div>
          </div>

          <div className="card col-span-2 lg:col-span-1">
            <div className="card-content space-y-3">
              <div className="w-10 h-10 rounded-lg bg-green-100 dark:bg-green-950 text-green-600 dark:text-green-400 flex items-center justify-center">
                <Target size={20} />
              </div>
              <h3 className="text-sm font-medium text-slate-600 dark:text-slate-400">DRs Hit</h3>
              {isLoadingProfile ? (
                <Loader2 size={24} className="animate-spin text-slate-400" />
              ) : (
                <p className="text-3xl sm:text-4xl font-bold text-slate-900 dark:text-white">{displayUser?.drs_hit ?? 0}</p>
              )}
            </div>
          </div>
        </div>

        <div className="grid grid-cols-1 min-[1150px]:grid-cols-[1.4fr_1fr] gap-4 sm:gap-6 items-start">
          <div className="card">
            <div className="card-header">
              <h3 className="text-lg font-semibold text-slate-900 dark:text-white">Quick actions</h3>
            </div>
            <div className="card-content grid grid-cols-1 sm:grid-cols-2 gap-3">
              {quickActions.map(({ href, label, description, icon: Icon }) => (
                <button
                  key={href}
                  onClick={() => navigate(href)}
                  className="flex items-center gap-3 p-3 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 hover:bg-blue-50 dark:hover:bg-blue-950 text-left transition-colors"
                >
                  <div className="w-9 h-9 rounded-lg bg-blue-100 dark:bg-blue-900 text-blue-600 dark:text-blue-400 flex items-center justify-center flex-shrink-0">
                    <Icon size={18} />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="text-sm font-semibold text-slate-900 dark:text-white">{label}</div>
                    <div className="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{description}</div>
                  </div>
                  <ChevronRight size={18} className="text-slate-400 flex-shrink-0 hidden sm:block" />
                </button>
              ))}
            </div>
          </div>

          <div className="card">
            <div className="card-header flex items-center justify-between">
              <h3 className="text-lg font-semibold text-slate-900 dark:text-white">Account Information</h3>
              <button
                onClick={() => setIsEditOpen(true)}
                className="flex items-center gap-2 p-2 hover:bg-blue-50 dark:hover:bg-blue-950 rounded text-blue-600 dark:text-blue-400 transition-colors"
              >
                <Edit2 size={18} />
                <span className="text-sm">Edit Profile</span>
              </button>
            </div>
            <div className="card-content">
              {isLoadingProfile && (
                <div className="flex items-center justify-center py-8">
                  <Loader2 size={24} className="animate-spin text-slate-400" />
                </div>
              )}
              {!isLoadingProfile && (
                <dl className="space-y-3">
                  {[
                    { label: 'Name', value: displayUser?.name },
                    { label: 'Email', value: displayUser?.email },
                    { label: 'IR ID', value: displayUser?.ir_id },
                    { label: 'Phone', value: displayUser?.phone },
                    { label: 'Role', value: displayUser?.role, uppercase: true },
                    { label: 'Status', value: displayUser?.status },
                  ].map(({ label, value, uppercase }) => (
                    <div key={label} className="pt-3 border-t border-slate-200 dark:border-slate-700 first:border-t-0 first:pt-0">
                      <dt className="text-xs text-slate-500 dark:text-slate-400">{label}</dt>
                      <dd className={`font-medium text-slate-900 dark:text-white break-words ${uppercase ? 'uppercase' : ''}`}>{value}</dd>
                    </div>
                  ))}
                </dl>
              )}
            </div>
          </div>
        </div>
      </div>

      {isEditOpen && displayUser && (
        <EditProfileModal
          user={displayUser}
          onClose={() => setIsEditOpen(false)}
          onSuccess={() => {
            setIsEditOpen(false)
            queryClient.invalidateQueries({ queryKey: ['users', user?.id] })
          }}
        />
      )}
    </DashboardLayout>
  )
}

interface EditProfileModalProps {
  user: User
  onClose: () => void
  onSuccess: () => void
}

const EditProfileModal = ({ user, onClose, onSuccess }: EditProfileModalProps) => {
  const queryClient = useQueryClient()
  const [form, setForm] = useState({
    name: user.name,
    email: user.email,
    phone: user.phone,
    status: user.status || '',
  })
  const [updateError, setUpdateError] = useState<string | null>(null)

  const updateMutation = useMutation({
    mutationFn: async () => {
      const res = await api.put<User>(`/users/${user.id}`, form)
      return res.data
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      setUpdateError(null)
      onSuccess()
    },
    onError: (error) => {
      setUpdateError(getErrorMessage(error))
    },
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    updateMutation.mutate()
  }

  return (
    <div className="modal-overlay">
      <div className="modal-sheet bg-white dark:bg-slate-900 rounded-lg max-w-md w-full">
        <div className="card-header">
          <h3 className="text-lg font-semibold text-slate-900 dark:text-white">Edit Profile</h3>
        </div>
        <form onSubmit={handleSubmit}>
          <div className="card-content space-y-4">
            {updateError && (
              <div className="text-red-600 dark:text-red-400 text-sm">{updateError}</div>
            )}
            <div>
              <label className="label">Name *</label>
              <input
                type="text"
                required
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                className="input"
              />
            </div>
            <div>
              <label className="label">Email *</label>
              <input
                type="email"
                required
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value.toLowerCase() })}
                className="input"
              />
            </div>
            <div>
              <label className="label">Phone *</label>
              <input
                type="tel"
                required
                value={form.phone}
                onChange={(e) => setForm({ ...form, phone: e.target.value })}
                className="input"
              />
            </div>
            <div>
              <label className="label">Status</label>
              <input
                type="text"
                value={form.status}
                onChange={(e) => setForm({ ...form, status: e.target.value })}
                className="input"
                placeholder="Optional"
              />
            </div>
          </div>
          <div className="card-footer flex gap-3 justify-end">
            <button
              type="button"
              onClick={() => {
                onClose()
                setUpdateError(null)
              }}
              className="btn-secondary"
            >
              Cancel
            </button>
            <button type="submit" disabled={updateMutation.isPending} className="btn-primary">
              {updateMutation.isPending ? 'Saving...' : 'Save'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
