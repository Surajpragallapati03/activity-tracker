import { useState, useMemo } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useAuth } from '../hooks/useAuth'
import { DashboardLayout } from '../layouts/DashboardLayout'
import api from '../services/api'
import { getErrorMessage } from '../services/errors'
import type { User, Info, Invite, Plan } from '../types/auth'
import { Plus, Edit2, Trash2, Search, ChevronLeft, ChevronRight, Loader2, AlertCircle, Eye } from 'lucide-react'
import { DateFilter } from '../components/DateFilter'
import { OwnerPicker } from '../components/OwnerPicker'
import { EditPlanModal } from '../components/EditPlanModal'
import { CreatePlanModal } from '../components/CreatePlanModal'
import { FeelGoodModal } from '../components/FeelGoodModal'
import { getDateRangeForPreset, type DatePreset } from '../utils/dates'
import { formatTimeTo12Hour } from '../config/scheduler'

interface ListResponse {
  data: Plan[]
  total: number
  page: number
  limit: number
}

interface UserListResponse {
  data: User[]
  total: number
  page: number
  limit: number
}

interface InfoListResponse {
  data: Info[]
  total: number
  page: number
  limit: number
}

interface InviteListResponse {
  data: Invite[]
  total: number
  page: number
  limit: number
}

export const Plans = () => {
  const { user: currentUser } = useAuth()
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [selectedOwnerIrId, setSelectedOwnerIrId] = useState<string | 'all'>('all')
  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [editingPlan, setEditingPlan] = useState<Plan | null>(null)
  const [viewingPlan, setViewingPlan] = useState<Plan | null>(null)
  const [deleteConfirm, setDeleteConfirm] = useState<Plan | null>(null)
  const [feelGoodPlan, setFeelGoodPlan] = useState<Plan | null>(null)
  const [cancelFeelGoodPlan, setCancelFeelGoodPlan] = useState<Plan | null>(null)
  const [createError, setCreateError] = useState<string | null>(null)
  const [updateError, setUpdateError] = useState<string | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [feelGoodError, setFeelGoodError] = useState<string | null>(null)
  const [cancelFeelGoodError, setCancelFeelGoodError] = useState<string | null>(null)
  const [datePreset, setDatePreset] = useState<DatePreset>('all')
  const [customStartDate, setCustomStartDate] = useState('')
  const [customEndDate, setCustomEndDate] = useState('')
  const [selectedPipelineStatus, setSelectedPipelineStatus] = useState<string>('all')

  const limit = 20

  const dateRange = useMemo(() => {
    const range = getDateRangeForPreset(datePreset)
    if (datePreset === 'custom') {
      return { startDate: customStartDate, endDate: customEndDate }
    }
    return range
  }, [datePreset, customStartDate, customEndDate])

  const { data, isLoading, error } = useQuery({
    queryKey: ['plans', page, search, selectedOwnerIrId, dateRange?.startDate, dateRange?.endDate, selectedPipelineStatus],
    queryFn: async () => {
      const params: any = { page, limit, search: search || undefined }
      if (selectedOwnerIrId !== 'all') {
        params.ir_id = selectedOwnerIrId
      }
      if (dateRange?.startDate && dateRange?.endDate) {
        params.start_date = dateRange.startDate
        params.end_date = dateRange.endDate
      }
      if (selectedPipelineStatus !== 'all') {
        params.pipeline_status = selectedPipelineStatus
      }
      const res = await api.get<ListResponse>('/plans', { params })
      return res.data
    },
  })

  const { data: allUsers } = useQuery({
    queryKey: ['users-for-ir-selector'],
    queryFn: async () => {
      const res = await api.get<UserListResponse>('/users', {
        params: { limit: 1000 },
      })
      return res.data.data
    },
  })

  const { data: allInfos } = useQuery({
    queryKey: ['infos-for-plan-selector'],
    queryFn: async () => {
      const res = await api.get<InfoListResponse>('/infos', {
        params: { limit: 1000 },
      })
      return res.data.data
    },
  })

  const { data: allInvites } = useQuery({
    queryKey: ['invites-for-plan-selector'],
    queryFn: async () => {
      const res = await api.get<InviteListResponse>('/invites', {
        params: { limit: 1000 },
      })
      return res.data.data
    },
  })

  const createMutation = useMutation({
    mutationFn: async (req: any) => {
      const endpoint = req.use_dkd ? '/plans/create-with-dkd' : '/plans'
      const res = await api.post<Plan>(endpoint, req)
      return res.data
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['plans'] })
      queryClient.invalidateQueries({ queryKey: ['infos-for-plan-selector'] })
      queryClient.invalidateQueries({ queryKey: ['invites-for-plan-selector'] })
      setIsCreateOpen(false)
      setCreateError(null)
    },
    onError: (error) => {
      setCreateError(getErrorMessage(error))
    },
  })

  const updateMutation = useMutation({
    mutationFn: async (req: any) => {
      const res = await api.put<Plan>(`/plans/${editingPlan!.id}`, req)
      return res.data
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['plans'] })
      setEditingPlan(null)
      setUpdateError(null)
    },
    onError: (error) => {
      setUpdateError(getErrorMessage(error))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: async (id: string) => {
      await api.delete(`/plans/${id}`)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['plans'] })
      queryClient.invalidateQueries({ queryKey: ['invites-scheduler'] })
      queryClient.invalidateQueries({ queryKey: ['fg-invites-scheduler'] })
      setDeleteConfirm(null)
      setDeleteError(null)
    },
    onError: (error) => {
      setDeleteError(getErrorMessage(error))
    },
  })

  const invalidateFeelGoodQueries = () => {
    queryClient.invalidateQueries({ queryKey: ['plans'] })
    queryClient.invalidateQueries({ queryKey: ['invites-scheduler'] })
    queryClient.invalidateQueries({ queryKey: ['fg-invites-scheduler'] })
  }

  const createFGMutation = useMutation({
    mutationFn: async (data: { meeting_date: string; meeting_time: string | null; mode: string }) => {
      const res = await api.post(`/plans/${feelGoodPlan!.id}/fg-invite`, data)
      return res.data
    },
    onSuccess: () => {
      invalidateFeelGoodQueries()
      setFeelGoodPlan(null)
      setFeelGoodError(null)
    },
    onError: (error) => {
      setFeelGoodError(getErrorMessage(error))
    },
  })

  const updateFGMutation = useMutation({
    mutationFn: async (data: { meeting_date: string; meeting_time: string | null; mode: string }) => {
      const res = await api.put(`/plans/${feelGoodPlan!.id}/fg-invite`, data)
      return res.data
    },
    onSuccess: () => {
      invalidateFeelGoodQueries()
      setFeelGoodPlan(null)
      setFeelGoodError(null)
    },
    onError: (error) => {
      setFeelGoodError(getErrorMessage(error))
    },
  })

  const cancelFGMutation = useMutation({
    mutationFn: async (planId: string) => {
      await api.delete(`/plans/${planId}/fg-invite`)
    },
    onSuccess: () => {
      invalidateFeelGoodQueries()
      setCancelFeelGoodPlan(null)
      setCancelFeelGoodError(null)
    },
    onError: (error) => {
      setCancelFeelGoodError(getErrorMessage(error))
    },
  })

  const downlines = useMemo(() => {
    if (!allUsers || !currentUser) return new Set()
    const result = new Set<string>()
    const buildMap = (userId: string) => {
      allUsers.forEach((u: User) => {
        if (u.upline_id === userId) {
          result.add(u.id)
          buildMap(u.id)
        }
      })
    }
    buildMap(currentUser.id)
    return result
  }, [allUsers, currentUser])

  const isDownline = (u: User) => downlines.has(u.id)

  const getOwnersForActivitySelector = useMemo(() => {
    if (!allUsers || !currentUser) return []
    if (currentUser.role === 'admin') return allUsers
    return allUsers.filter((u) => u.id === currentUser.id || isDownline(u))
  }, [allUsers, currentUser])

  const handleOwnerSelect = (irId: string) => {
    setSelectedOwnerIrId(irId)
    setPage(1)
  }

  const canCreatePlan = !!currentUser
  const canEditPlan = (plan: Plan) => {
    if (!currentUser) return false
    if (currentUser.role === 'admin') return true
    const owner = allUsers?.find((u) => u.ir_id === plan.ir_id)
    if (!owner) return false
    return owner.id === currentUser.id || downlines.has(owner.id)
  }
  const canDeletePlan = (plan: Plan) => {
    if (!currentUser) return false
    if (currentUser.role === 'admin') return true
    const owner = allUsers?.find((u) => u.ir_id === plan.ir_id)
    if (!owner) return false
    return owner.id === currentUser.id || downlines.has(owner.id)
  }
  const canManageFeelGood = (plan: Plan) => {
    if (!currentUser) return false
    if (currentUser.role === 'admin') return true
    const owner = allUsers?.find((u) => u.ir_id === plan.ir_id)
    if (!owner) return false
    return owner.id === currentUser.id || downlines.has(owner.id)
  }

  const visiblePlans = useMemo(() => {
    if (!data || !currentUser || !allUsers) return data?.data || []
    if (currentUser.role === 'admin') return data.data
    const accessibleIRs = new Set<string>()
    accessibleIRs.add(currentUser.ir_id)
    downlines.forEach((userId) => {
      const user = allUsers.find((u) => u.id === userId)
      if (user) accessibleIRs.add(user.ir_id)
    })
    return data.data.filter((plan) => accessibleIRs.has(plan.ir_id))
  }, [data, currentUser, allUsers, downlines])

  const handleSearch = (e: React.ChangeEvent<HTMLInputElement>) => {
    setSearch(e.target.value)
    setPage(1)
  }

  const handleDatePresetChange = (preset: DatePreset) => {
    setDatePreset(preset)
    setPage(1)
  }

  const handleCustomDateChange = (type: 'start' | 'end', value: string) => {
    if (type === 'start') {
      setCustomStartDate(value)
    } else {
      setCustomEndDate(value)
    }
    setPage(1)
  }

  const handlePipelineStatusChange = (status: string) => {
    setSelectedPipelineStatus(status)
    setPage(1)
  }

  return (
    <DashboardLayout>
      <div className="space-y-6">
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h2 className="text-3xl font-bold text-slate-900 dark:text-white">Plans</h2>
            <p className="mt-1 text-slate-600 dark:text-slate-400">Manage prospect plans</p>
          </div>
          {canCreatePlan && (
            <button
              onClick={() => setIsCreateOpen(true)}
              className="btn-primary gap-2"
            >
              <Plus size={20} />
              <span>Add Plan</span>
            </button>
          )}
        </div>

        <div className="card">
          <div className="card-content border-b border-slate-200 dark:border-slate-700 space-y-4">
            <div>
              <label className="label text-sm">Activity Owner</label>
              <OwnerPicker
                value={selectedOwnerIrId}
                onChange={handleOwnerSelect}
                options={getOwnersForActivitySelector}
                label="Activity Owner"
                allOption={{ value: 'all', label: 'All' }}
                placeholder="Select owner"
              />
            </div>

            <div className="border-t border-slate-200 dark:border-slate-700 pt-4">
              <DateFilter
                preset={datePreset}
                onPresetChange={handleDatePresetChange}
                startDate={customStartDate}
                onStartDateChange={(date) => handleCustomDateChange('start', date)}
                endDate={customEndDate}
                onEndDateChange={(date) => handleCustomDateChange('end', date)}
              />
            </div>

            <div className="border-t border-slate-200 dark:border-slate-700 pt-4">
              <label className="label text-sm">Pipeline Status</label>
              <select
                value={selectedPipelineStatus}
                onChange={(e) => handlePipelineStatusChange(e.target.value)}
                className="input"
              >
                <option value="all">All</option>
                <option value="tentative">Tentative</option>
                <option value="strong">Strong</option>
                <option value="sureshot">Sureshot</option>
                <option value="kiv">KIV</option>
                <option value="done">Done</option>
              </select>
            </div>

            <div className="flex gap-2">
              <Search size={20} className="text-slate-400 flex-shrink-0 mt-1" />
              <input
                type="text"
                placeholder="Search..."
                value={search}
                onChange={handleSearch}
                className="input"
              />
            </div>
          </div>

          {error && (
            <div className="card-content bg-red-50 text-red-700 flex gap-3">
              <AlertCircle size={20} className="flex-shrink-0 mt-0.5" />
              <span>Failed to load plans</span>
            </div>
          )}

          {isLoading ? (
            <div className="card-content flex justify-center py-12">
              <Loader2 size={24} className="animate-spin text-slate-400" />
            </div>
          ) : visiblePlans.length === 0 ? (
            <div className="card-content text-center py-12">
              <p className="text-slate-600 dark:text-slate-400">No plans found</p>
            </div>
          ) : (
            <>
              <div className="overflow-x-auto">
                <table className="w-full data-table">
                  <thead className="bg-slate-50 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700">
                    <tr>
                      <th className="px-6 py-3 text-left text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">Prospect Name</th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">UL1</th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">UL2</th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">Quoted Amount</th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">Expected UV</th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">Pipeline</th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">IR ID</th>
                      <th className="px-6 py-3 text-right text-xs font-medium text-slate-700 dark:text-slate-300 uppercase">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-200">
                    {visiblePlans.map((plan) => {
                      const invite = allInvites?.find((i) => i.id === plan.invite_id)
                      const info = allInfos?.find((i) => i.id === invite?.info_id)
                      return (
                        <tr key={plan.id} className="hover:bg-slate-50 dark:bg-slate-800">
                          <td data-label="Prospect Name" className="px-6 py-4 text-sm font-medium text-slate-900 dark:text-white">{info?.prospect_name || 'NA'}</td>
                          <td data-label="UL1" className="px-6 py-4 text-sm text-slate-600 dark:text-slate-400">{plan.ul1 || 'NA'}</td>
                          <td data-label="UL2" className="px-6 py-4 text-sm text-slate-600 dark:text-slate-400">{plan.ul2 || 'NA'}</td>
                          <td data-label="Quoted Amount" className="px-6 py-4 text-sm text-slate-600 dark:text-slate-400">{plan.quoted_amount || 'NA'}</td>
                          <td data-label="Expected UV" className="px-6 py-4 text-sm text-slate-600 dark:text-slate-400">{plan.expected_uvs || 'NA'}</td>
                          <td data-label="Pipeline" className="px-6 py-4 text-sm text-slate-600 dark:text-slate-400">{plan.pipeline_status || 'tentative'}</td>
                          <td data-label="IR ID" className="px-6 py-4 text-sm text-slate-600 dark:text-slate-400">
                            <span className="owner-stack">
                              <span className="block font-medium text-slate-900 dark:text-white">{plan.ir_id}</span>
                              {plan.owner_name && <span className="block text-xs text-slate-500 dark:text-slate-400">{plan.owner_name}</span>}
                            </span>
                          </td>
                          <td data-label="Actions" className="px-6 py-4 text-right">
                            <div className="flex flex-col items-end gap-1">
                              <div className="flex flex-wrap justify-end items-center gap-2">
                                <button
                                  onClick={() => setViewingPlan(plan)}
                                  className="p-2 hover:bg-slate-100 dark:bg-slate-800 dark:hover:bg-slate-700 rounded text-slate-600 dark:text-slate-400"
                                  title="View plan"
                                >
                                  <Eye size={18} />
                                </button>
                                {canEditPlan(plan) && (
                                  <button
                                    onClick={() => setEditingPlan(plan)}
                                    className="p-2 hover:bg-blue-50 rounded text-blue-600"
                                    title="Edit plan"
                                  >
                                    <Edit2 size={18} />
                                  </button>
                                )}
                                {canDeletePlan(plan) && (
                                  <button
                                    onClick={() => setDeleteConfirm(plan)}
                                    className="p-2 hover:bg-red-50 rounded text-red-600"
                                    title="Delete plan"
                                  >
                                    <Trash2 size={18} />
                                  </button>
                                )}
                                {canManageFeelGood(plan) && (
                                  !plan.fg_invite ? (
                                    <button
                                      onClick={() => setFeelGoodPlan(plan)}
                                      className="px-3 py-1.5 text-sm rounded bg-blue-600 text-white hover:bg-blue-700 whitespace-nowrap"
                                      title="Create a FeelGood for this plan"
                                    >
                                      Create FeelGood
                                    </button>
                                  ) : (
                                    <>
                                      <button
                                        onClick={() => setFeelGoodPlan(plan)}
                                        className="px-3 py-1.5 text-sm rounded border border-blue-200 dark:border-blue-800 text-blue-600 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/20 whitespace-nowrap"
                                        title="Edit linked FeelGood"
                                      >
                                        Edit FeelGood
                                      </button>
                                      <button
                                        onClick={() => setCancelFeelGoodPlan(plan)}
                                        className="px-3 py-1.5 text-sm rounded border border-red-200 dark:border-red-800 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 whitespace-nowrap"
                                        title="Cancel FeelGood"
                                      >
                                        Cancel FeelGood
                                      </button>
                                    </>
                                  )
                                )}
                              </div>
                              {canManageFeelGood(plan) && plan.fg_invite && (
                                <span className="text-xs text-slate-500 dark:text-slate-400 whitespace-nowrap">
                                  {plan.fg_invite.meeting_date} · {formatTimeTo12Hour(plan.fg_invite.meeting_time)} · {plan.fg_invite.mode}
                                </span>
                              )}
                            </div>
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>

              {data && data.total > limit && (
                <div className="card-footer flex items-center justify-between">
                  <span className="text-sm text-slate-600 dark:text-slate-400">
                    Showing {(page - 1) * limit + 1} to {Math.min(page * limit, data.total)} of {data.total}
                  </span>
                  <div className="flex gap-2">
                    <button
                      onClick={() => setPage((p) => Math.max(1, p - 1))}
                      disabled={page === 1}
                      className="p-2 hover:bg-slate-100 dark:bg-slate-800 dark:hover:bg-slate-700 rounded disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ChevronLeft size={18} />
                    </button>
                    <span className="px-3 py-2 text-sm font-medium">{page}</span>
                    <button
                      onClick={() => setPage((p) => (data && p * limit < data.total ? p + 1 : p))}
                      disabled={!data || page * limit >= data.total}
                      className="p-2 hover:bg-slate-100 dark:bg-slate-800 dark:hover:bg-slate-700 rounded disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ChevronRight size={18} />
                    </button>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      </div>

      {isCreateOpen && (
        <CreatePlanModal
          onClose={() => {
            setIsCreateOpen(false)
            setCreateError(null)
          }}
          onSubmit={(data) => createMutation.mutate(data)}
          isLoading={createMutation.isPending}
          error={createError}
          users={getOwnersForActivitySelector}
          invites={allInvites || []}
          infos={allInfos || []}
          currentUser={currentUser}
        />
      )}

      {viewingPlan && (
        <ViewPlanModal
          plan={viewingPlan}
          invite={allInvites?.find((i) => i.id === viewingPlan.invite_id)}
          info={allInfos?.find((i) => i.id === allInvites?.find((inv) => inv.id === viewingPlan.invite_id)?.info_id)}
          onClose={() => setViewingPlan(null)}
        />
      )}

      {editingPlan && (
        <EditPlanModal
          plan={editingPlan}
          invite={allInvites?.find((i) => i.id === editingPlan.invite_id)}
          info={allInfos?.find((i) => i.id === allInvites?.find((inv) => inv.id === editingPlan.invite_id)?.info_id)}
          onClose={() => {
            setEditingPlan(null)
            setUpdateError(null)
          }}
          onSubmit={(data) => updateMutation.mutate(data)}
          isLoading={updateMutation.isPending}
          error={updateError}
          users={getOwnersForActivitySelector}
          currentUser={currentUser}
        />
      )}

      {deleteConfirm && (
        <DeleteConfirmModal
          info={allInfos?.find((i) => i.id === allInvites?.find((inv) => inv.id === deleteConfirm.invite_id)?.info_id)}
          onCancel={() => {
            setDeleteConfirm(null)
            setDeleteError(null)
          }}
          onConfirm={() => deleteMutation.mutate(deleteConfirm.id)}
          isLoading={deleteMutation.isPending}
          error={deleteError}
        />
      )}

      {feelGoodPlan && (
        <FeelGoodModal
          plan={feelGoodPlan}
          prospectName={
            allInfos?.find((i) => i.id === allInvites?.find((inv) => inv.id === feelGoodPlan.invite_id)?.info_id)
              ?.prospect_name || 'NA'
          }
          existingFGInvite={feelGoodPlan.fg_invite ?? null}
          onClose={() => {
            setFeelGoodPlan(null)
            setFeelGoodError(null)
          }}
          onSubmit={(data) =>
            feelGoodPlan.fg_invite ? updateFGMutation.mutate(data) : createFGMutation.mutate(data)
          }
          isLoading={createFGMutation.isPending || updateFGMutation.isPending}
          error={feelGoodError}
        />
      )}

      {cancelFeelGoodPlan && (
        <CancelFeelGoodConfirmModal
          prospectName={
            allInfos?.find(
              (i) => i.id === allInvites?.find((inv) => inv.id === cancelFeelGoodPlan.invite_id)?.info_id
            )?.prospect_name || 'NA'
          }
          onCancel={() => {
            setCancelFeelGoodPlan(null)
            setCancelFeelGoodError(null)
          }}
          onConfirm={() => cancelFGMutation.mutate(cancelFeelGoodPlan.id)}
          isLoading={cancelFGMutation.isPending}
          error={cancelFeelGoodError}
        />
      )}
    </DashboardLayout>
  )
}

interface ViewPlanModalProps {
  plan: Plan
  invite?: Invite
  info?: Info
  onClose: () => void
}

const ViewPlanModal = ({ plan, info, onClose }: ViewPlanModalProps) => {
  return (
    <div className="modal-overlay">
      <div className="modal-sheet bg-white dark:bg-slate-900 rounded-lg max-w-md w-full">
        <div className="card-header">
          <h3 className="text-lg font-semibold text-slate-900 dark:text-white">Plan Details</h3>
        </div>
        <div className="card-content space-y-4">
          <div>
            <label className="label">Prospect Name</label>
            <p className="text-slate-700 dark:text-slate-300">{info?.prospect_name || 'NA'}</p>
          </div>
          <div>
            <label className="label">UL1</label>
            <p className="text-slate-700 dark:text-slate-300">{plan.ul1 || 'NA'}</p>
          </div>
          <div>
            <label className="label">UL2</label>
            <p className="text-slate-700 dark:text-slate-300">{plan.ul2 || 'NA'}</p>
          </div>
          <div>
            <label className="label">Quoted Amount</label>
            <p className="text-slate-700 dark:text-slate-300">{plan.quoted_amount || 'NA'}</p>
          </div>
          <div>
            <label className="label">Expected UV</label>
            <p className="text-slate-700 dark:text-slate-300">{plan.expected_uvs || 'NA'}</p>
          </div>
          <div>
            <label className="label">Pipeline Status</label>
            <p className="text-slate-700 dark:text-slate-300">{plan.pipeline_status || 'tentative'}</p>
          </div>
          <div>
            <label className="label">Remarks</label>
            <p className="text-slate-700 dark:text-slate-300">{plan.remarks || 'NA'}</p>
          </div>
          <div>
            <label className="label">IR ID</label>
            <p className="text-slate-700 dark:text-slate-300">{plan.ir_id}{plan.owner_name ? ` — ${plan.owner_name}` : ''}</p>
          </div>
          {plan.created_at && (
            <div>
              <label className="label">Created</label>
              <p className="text-slate-700 dark:text-slate-300 text-sm">{new Date(plan.created_at).toLocaleString()}</p>
            </div>
          )}
          {plan.updated_at && (
            <div>
              <label className="label">Updated</label>
              <p className="text-slate-700 dark:text-slate-300 text-sm">{new Date(plan.updated_at).toLocaleString()}</p>
            </div>
          )}
        </div>
        <div className="card-footer flex gap-3 justify-end">
          <button onClick={onClose} className="btn-secondary">
            Close
          </button>
        </div>
      </div>
    </div>
  )
}

interface DeleteConfirmModalProps {
  info?: Info
  onCancel: () => void
  onConfirm: () => void
  isLoading: boolean
  error: string | null
}

const DeleteConfirmModal = ({ info, onCancel, onConfirm, isLoading, error }: DeleteConfirmModalProps) => {
  return (
    <div className="modal-overlay">
      <div className="modal-sheet bg-white dark:bg-slate-900 rounded-lg max-w-md w-full">
        <div className="card-header">
          <h3 className="text-lg font-semibold text-red-600">Delete Plan</h3>
        </div>
        <div className="card-content space-y-4">
          {error && <div className="text-red-600 text-sm">{error}</div>}
          <p className="text-slate-600 dark:text-slate-400">
            Are you sure you want to delete plan for <strong>{info?.prospect_name}</strong>? This action cannot be undone.
          </p>
        </div>
        <div className="card-footer flex gap-3 justify-end">
          <button onClick={onCancel} className="btn-secondary">
            Cancel
          </button>
          <button onClick={onConfirm} disabled={isLoading} className="btn-danger">
            {isLoading ? 'Deleting...' : 'Delete'}
          </button>
        </div>
      </div>
    </div>
  )
}

interface CancelFeelGoodConfirmModalProps {
  prospectName: string
  onCancel: () => void
  onConfirm: () => void
  isLoading: boolean
  error: string | null
}

const CancelFeelGoodConfirmModal = ({
  prospectName,
  onCancel,
  onConfirm,
  isLoading,
  error,
}: CancelFeelGoodConfirmModalProps) => {
  return (
    <div className="modal-overlay">
      <div className="modal-sheet bg-white dark:bg-slate-900 rounded-lg max-w-md w-full">
        <div className="card-header">
          <h3 className="text-lg font-semibold text-red-600">Cancel FeelGood</h3>
        </div>
        <div className="card-content space-y-4">
          {error && <div className="text-red-600 text-sm">{error}</div>}
          <p className="text-slate-600 dark:text-slate-400">
            Cancel <strong>{prospectName}'s FeelGood</strong>? This removes the FG meeting from Plan Scheduler and
            Telegram. The original Plan and Invite remain unchanged.
          </p>
        </div>
        <div className="card-footer flex gap-3 justify-end">
          <button onClick={onCancel} className="btn-secondary">
            Keep FeelGood
          </button>
          <button onClick={onConfirm} disabled={isLoading} className="btn-danger">
            {isLoading ? 'Cancelling...' : 'Cancel FeelGood'}
          </button>
        </div>
      </div>
    </div>
  )
}
