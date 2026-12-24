import { useState, useMemo } from 'react'
import type { User, Invite, Info } from '../types/auth'
import { OwnerPicker } from './OwnerPicker'

interface LockedInviteContext {
  invite: Invite
  ownerIrId: string
  prospectName: string
}

interface CreatePlanModalProps {
  onClose: () => void
  onSubmit: (data: any) => void
  isLoading: boolean
  error: string | null
  users: User[]
  invites: Invite[]
  infos: Info[]
  currentUser: User | null
  // When set, the modal opens "from an Invite" (BR-04): the Invite, its
  // owner and prospect are locked read-only context — no owner/invite
  // selector and no DKD option.
  lockedInvite?: LockedInviteContext
}

export const CreatePlanModal = ({
  onClose,
  onSubmit,
  isLoading,
  error,
  users,
  invites,
  infos,
  currentUser,
  lockedInvite,
}: CreatePlanModalProps) => {
  const [selectedOwnerId, setSelectedOwnerId] = useState<string>(currentUser?.id || '')
  const [useDKD, setUseDKD] = useState(false)
  const [form, setForm] = useState({
    invite_id: lockedInvite?.invite.id || '',
    prospect_name: '',
    phone: '',
    info_status: '',
    mode: 'virtual',
    ul1: '',
    ul2: '',
    quoted_amount: '',
    expected_uvs: '',
    remarks: '',
    pipeline_status: 'tentative',
  })

  const selectedOwnerUser = lockedInvite ? undefined : users?.find((u) => u.id === selectedOwnerId)
  const isOwnerSelected = lockedInvite ? true : !!selectedOwnerUser

  const authorizingOwners = useMemo(() => {
    if (!currentUser || !users) return []
    if (currentUser.role === 'admin') return users
    const downlines = new Set<string>()
    const buildMap = (userId: string) => {
      users.forEach((u: User) => {
        if (u.upline_id === userId) {
          downlines.add(u.id)
          buildMap(u.id)
        }
      })
    }
    buildMap(currentUser.id)
    return users.filter((u) => u.id === currentUser.id || downlines.has(u.id))
  }, [users, currentUser])

  const sortedOwners = useMemo(() => {
    if (!currentUser) return authorizingOwners
    return [...authorizingOwners].sort((a, b) => {
      if (a.id === currentUser.id) return -1
      if (b.id === currentUser.id) return 1
      return 0
    })
  }, [authorizingOwners, currentUser])

  const availableInvites = useMemo(() => {
    if (lockedInvite || !isOwnerSelected || !selectedOwnerUser) return []
    // Exclude invites that already have a linked plan (BR-04 one-to-one).
    return (invites || []).filter((invite) => invite.ir_id === selectedOwnerUser.ir_id && !invite.plan_id)
  }, [lockedInvite, isOwnerSelected, selectedOwnerUser, invites])

  const handleOwnerSelect = (userId: string) => {
    setSelectedOwnerId(userId)
    setForm({ ...form, invite_id: '', prospect_name: '', phone: '', info_status: '' })
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()

    if (lockedInvite) {
      const submitData = {
        use_dkd: false,
        ir_id: lockedInvite.ownerIrId,
        invite_id: lockedInvite.invite.id,
        ul1: form.ul1,
        ul2: form.ul2,
        quoted_amount: form.quoted_amount || '',
        expected_uvs: form.expected_uvs ? parseFloat(form.expected_uvs) : 0,
        remarks: form.remarks || undefined,
        pipeline_status: form.pipeline_status,
      }
      onSubmit(submitData)
      return
    }

    if (!selectedOwnerUser) return

    if (useDKD) {
      if (!form.prospect_name) return
      const submitData = {
        use_dkd: true,
        ir_id: selectedOwnerUser.ir_id,
        prospect_name: form.prospect_name,
        phone: form.phone || null,
        info_status: '',
        mode: form.mode || 'virtual',
        ul1: form.ul1,
        ul2: form.ul2,
        quoted_amount: form.quoted_amount || '',
        expected_uvs: form.expected_uvs ? parseFloat(form.expected_uvs) : 0,
        remarks: form.remarks || undefined,
        pipeline_status: form.pipeline_status,
      }
      onSubmit(submitData)
    } else {
      if (!form.invite_id) return
      const submitData = {
        use_dkd: false,
        ir_id: selectedOwnerUser.ir_id,
        invite_id: form.invite_id,
        ul1: form.ul1,
        ul2: form.ul2,
        quoted_amount: form.quoted_amount || '',
        expected_uvs: form.expected_uvs ? parseFloat(form.expected_uvs) : 0,
        remarks: form.remarks || '',
        pipeline_status: form.pipeline_status,
      }
      onSubmit(submitData)
    }
  }

  return (
    <div className="modal-overlay">
      <div className="modal-sheet bg-white dark:bg-slate-900 rounded-lg max-w-md w-full">
        <div className="card-header">
          <h3 className="text-lg font-semibold text-slate-900 dark:text-white">Create Plan</h3>
        </div>
        <form onSubmit={handleSubmit}>
          <div className="card-content space-y-4">
            {error && <div className="text-red-600 text-sm">{error}</div>}

            {lockedInvite ? (
              <div className="rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-3 space-y-2">
                <div>
                  <label className="label">Linked Invite / Prospect</label>
                  <p className="text-slate-900 dark:text-white font-medium">{lockedInvite.prospectName}</p>
                </div>
                <div>
                  <label className="label">Activity Owner — read-only</label>
                  <p className="text-slate-700 dark:text-slate-300">{lockedInvite.ownerIrId}</p>
                </div>
              </div>
            ) : (
              <div>
                <label className="label">Activity Owner *</label>
                <OwnerPicker
                  value={selectedOwnerId}
                  onChange={handleOwnerSelect}
                  options={sortedOwners}
                  label="Activity Owner"
                  valueKey="id"
                  placeholder="Select owner"
                  currentUserId={currentUser?.id}
                />
              </div>
            )}

            {isOwnerSelected && (
              <>
                {!lockedInvite && (
                  <div className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      id="use-dkd"
                      checked={useDKD}
                      onChange={(e) => {
                        setUseDKD(e.target.checked)
                        if (e.target.checked) {
                          setForm({ ...form, invite_id: '', prospect_name: '', phone: '', info_status: '' })
                        } else {
                          setForm({ ...form, prospect_name: '', phone: '', info_status: '' })
                        }
                      }}
                      className="w-4 h-4"
                    />
                    <label htmlFor="use-dkd" className="label cursor-pointer">
                      Create with DKD (Info + Invite)
                    </label>
                  </div>
                )}

                {!lockedInvite && useDKD && (
                  <>
                    <div>
                      <label className="label">Prospect Name *</label>
                      <input
                        type="text"
                        required
                        value={form.prospect_name}
                        onChange={(e) => setForm({ ...form, prospect_name: e.target.value })}
                        className="input"
                        placeholder="Prospect name"
                      />
                    </div>
                    <div>
                      <label className="label">Phone</label>
                      <input
                        type="text"
                        value={form.phone}
                        onChange={(e) => setForm({ ...form, phone: e.target.value })}
                        className="input"
                        placeholder="Phone number"
                      />
                    </div>
                    <div>
                      <label className="label">Mode</label>
                      <select
                        value={form.mode}
                        onChange={(e) => setForm({ ...form, mode: e.target.value })}
                        className="input"
                      >
                        <option value="virtual">Virtual</option>
                        <option value="physical">Physical</option>
                      </select>
                    </div>
                  </>
                )}

                {!lockedInvite && !useDKD && (
                  <div>
                    <label className="label">Invite *</label>
                    <select
                      required
                      value={form.invite_id}
                      onChange={(e) => setForm({ ...form, invite_id: e.target.value })}
                      className="input"
                    >
                      <option value="">Select Invite</option>
                      {availableInvites.map((invite) => {
                        const info = infos?.find((i) => i.id === invite.info_id)
                        return (
                          <option key={invite.id} value={invite.id}>
                            {info?.prospect_name || 'Unknown'} ({info?.phone || 'N/A'})
                          </option>
                        )
                      })}
                    </select>
                  </div>
                )}

                <div>
                  <label className="label">UL1 *</label>
                  <input
                    type="text"
                    required
                    value={form.ul1}
                    onChange={(e) => setForm({ ...form, ul1: e.target.value })}
                    className="input"
                    placeholder="UL1"
                  />
                </div>
                <div>
                  <label className="label">UL2 *</label>
                  <input
                    type="text"
                    required
                    value={form.ul2}
                    onChange={(e) => setForm({ ...form, ul2: e.target.value })}
                    className="input"
                    placeholder="UL2"
                  />
                </div>
                <div>
                  <label className="label">Quoted Amount</label>
                  <input
                    type="text"
                    value={form.quoted_amount}
                    onChange={(e) => setForm({ ...form, quoted_amount: e.target.value })}
                    className="input"
                    placeholder="Quoted amount"
                  />
                </div>
                <div>
                  <label className="label">Expected UV *</label>
                  <input
                    type="number"
                    step="0.01"
                    required
                    value={form.expected_uvs}
                    onChange={(e) => setForm({ ...form, expected_uvs: e.target.value })}
                    className="input"
                    placeholder="Expected UV"
                  />
                </div>
                <div>
                  <label className="label">Pipeline Status</label>
                  <select
                    value={form.pipeline_status}
                    onChange={(e) => setForm({ ...form, pipeline_status: e.target.value })}
                    className="input"
                  >
                    <option value="tentative">Tentative</option>
                    <option value="strong">Strong</option>
                    <option value="sureshot">Sureshot</option>
                    <option value="done">Done</option>
                    <option value="kiv">KIV</option>
                  </select>
                </div>
                <div>
                  <label className="label">Remarks</label>
                  <textarea
                    value={form.remarks}
                    onChange={(e) => setForm({ ...form, remarks: e.target.value })}
                    className="input"
                    placeholder="Remarks"
                    rows={3}
                  />
                </div>
              </>
            )}
          </div>
          <div className="card-footer flex gap-3 justify-end">
            <button type="button" onClick={onClose} className="btn-secondary">
              Cancel
            </button>
            <button type="submit" disabled={isLoading || !isOwnerSelected} className="btn-primary">
              {isLoading ? 'Creating...' : 'Create'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
