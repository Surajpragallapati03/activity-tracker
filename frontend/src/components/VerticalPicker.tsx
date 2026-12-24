import { useMemo, useState } from 'react'
import type { User } from '../types/auth'

interface VerticalPickerProps {
  selected: string[]
  onToggle: (irId: string) => void
  options: User[]
  label: string
  currentUserId?: string
  className?: string
}

/**
 * Searchable multi-select: a search box filtering a scrollable checkbox list
 * by case-insensitive partial name or IR ID. Used for team-vertical selection.
 */
export const VerticalPicker = ({
  selected,
  onToggle,
  options,
  label,
  currentUserId,
  className = '',
}: VerticalPickerProps) => {
  const [searchInput, setSearchInput] = useState('')

  const filteredOptions = useMemo(() => {
    if (!searchInput) return options
    const q = searchInput.toLowerCase()
    return options.filter((u) => u.name.toLowerCase().includes(q) || u.ir_id.toLowerCase().includes(q))
  }, [options, searchInput])

  return (
    <div className={className}>
      <input
        type="search"
        placeholder="Search by name or IR ID..."
        value={searchInput}
        onChange={(e) => setSearchInput(e.target.value)}
        aria-label={`Search ${label}`}
        className="input text-sm mb-2"
        autoComplete="off"
      />
      <div className="space-y-2 max-h-48 overflow-y-auto border border-slate-300 dark:border-slate-600 bg-white dark:bg-slate-800 rounded-lg p-3">
        {options.length === 0 ? (
          <p className="text-sm text-slate-500 dark:text-slate-400">No users available</p>
        ) : filteredOptions.length === 0 ? (
          <p className="text-sm text-slate-500 dark:text-slate-400">No users found</p>
        ) : (
          filteredOptions.map((user) => (
            <label key={user.id} className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={selected.includes(user.ir_id)}
                onChange={() => onToggle(user.ir_id)}
                className="w-4 h-4 rounded border-slate-300 dark:border-slate-500 accent-blue-600"
              />
              <span className="text-sm text-slate-700 dark:text-slate-300">
                {user.name} ({user.ir_id})
                {user.id === currentUserId && ' (Me)'}
              </span>
            </label>
          ))
        )}
      </div>
    </div>
  )
}
