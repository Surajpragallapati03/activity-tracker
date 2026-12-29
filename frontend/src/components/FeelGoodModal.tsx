import { useState } from 'react'
import type { Plan, FGInvite } from '../types/auth'

interface FeelGoodModalProps {
  plan: Plan
  prospectName: string
  existingFGInvite: FGInvite | null
  onClose: () => void
  onSubmit: (data: { meeting_date: string; meeting_time: string | null; mode: string }) => void
  isLoading: boolean
  error: string | null
}

export const FeelGoodModal = ({
  plan,
  prospectName,
  existingFGInvite,
  onClose,
  onSubmit,
  isLoading,
  error,
}: FeelGoodModalProps) => {
  const isEdit = !!existingFGInvite
  const [form, setForm] = useState({
    meeting_date: existingFGInvite?.meeting_date || '',
    meeting_time: existingFGInvite?.meeting_time?.slice(0, 5) || '',
    mode: existingFGInvite?.mode || 'virtual',
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    onSubmit({
      meeting_date: form.meeting_date,
      meeting_time: form.meeting_time ? `${form.meeting_time}:00` : null,
      mode: form.mode,
    })
  }

  return (
    <div className="modal-overlay">
      <div className="modal-sheet bg-white dark:bg-slate-900 rounded-lg max-w-md w-full">
        <div className="card-header">
          <h3 className="text-lg font-semibold text-slate-900 dark:text-white">
            {isEdit ? 'Edit FeelGood' : 'Create FeelGood'}
          </h3>
        </div>
        <form onSubmit={handleSubmit}>
          <div className="card-content space-y-4">
            {error && <div className="text-red-600 text-sm">{error}</div>}

            <div className="rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-3 space-y-2">
              <div>
                <label className="label">Prospect</label>
                <p className="text-slate-900 dark:text-white font-medium">{prospectName}</p>
              </div>
              <div>
                <label className="label">Activity Owner — read-only</label>
                <p className="text-slate-700 dark:text-slate-300">
                  {plan.ir_id}
                  {plan.owner_name ? ` — ${plan.owner_name}` : ''}
                </p>
              </div>
            </div>

            <div>
              <label className="label">Meeting Date *</label>
              <input
                type="date"
                required
                value={form.meeting_date}
                onChange={(e) => setForm({ ...form, meeting_date: e.target.value })}
                className="input"
              />
            </div>
            <div>
              <label className="label">Meeting Time</label>
              <input
                type="time"
                value={form.meeting_time}
                onChange={(e) => setForm({ ...form, meeting_time: e.target.value })}
                className="input"
              />
              <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">Leave blank for TYTC</p>
            </div>
            <div>
              <label className="label">Meeting Mode *</label>
              <div className="flex gap-4 mt-1">
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="radio"
                    name="fg-mode"
                    value="virtual"
                    checked={form.mode === 'virtual'}
                    onChange={() => setForm({ ...form, mode: 'virtual' })}
                  />
                  <span className="text-slate-700 dark:text-slate-300">Virtual</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="radio"
                    name="fg-mode"
                    value="physical"
                    checked={form.mode === 'physical'}
                    onChange={() => setForm({ ...form, mode: 'physical' })}
                  />
                  <span className="text-slate-700 dark:text-slate-300">Physical</span>
                </label>
              </div>
            </div>
          </div>
          <div className="card-footer flex gap-3 justify-end">
            <button type="button" onClick={onClose} className="btn-secondary">
              Close
            </button>
            <button type="submit" disabled={isLoading} className="btn-primary">
              {isLoading ? 'Saving...' : isEdit ? 'Save Changes' : 'Create FeelGood'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
