import { useEffect, useMemo, useRef, useState } from 'react'
import { ChevronDown } from 'lucide-react'
import type { User } from '../types/auth'

interface AllOption {
  value: string
  label: string
}

interface OwnerPickerProps {
  value: string
  onChange: (value: string) => void
  options: User[]
  label: string
  /** Which field of User is used as each option's value. Defaults to 'ir_id'. */
  valueKey?: 'ir_id' | 'id'
  /** An optional leading "all"/"no selection" entry, e.g. { value: 'all', label: 'All' }. */
  allOption?: AllOption
  placeholder?: string
  disabled?: boolean
  /** Shows "(Me)" next to the matching option and in the closed-button label. */
  currentUserId?: string
  className?: string
}

/**
 * Searchable owner/user selector: a button that opens a panel with a search
 * input filtering `options` by case-insensitive partial name or IR ID. Used
 * everywhere a form or filter bar lets the user pick a single User.
 */
export const OwnerPicker = ({
  value,
  onChange,
  options,
  label,
  valueKey = 'ir_id',
  allOption,
  placeholder = 'Select...',
  disabled = false,
  currentUserId,
  className = '',
}: OwnerPickerProps) => {
  const [showDropdown, setShowDropdown] = useState(false)
  const [searchInput, setSearchInput] = useState('')
  const dropdownRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (dropdownRef.current && !dropdownRef.current.contains(event.target as Node)) {
        setShowDropdown(false)
      }
    }

    if (showDropdown) {
      document.addEventListener('mousedown', handleClickOutside)
      return () => document.removeEventListener('mousedown', handleClickOutside)
    }
  }, [showDropdown])

  const filteredOptions = useMemo(() => {
    if (!searchInput) return options
    const q = searchInput.toLowerCase()
    return options.filter((u) => u.name.toLowerCase().includes(q) || u.ir_id.toLowerCase().includes(q))
  }, [options, searchInput])

  const selected = useMemo(() => {
    if (allOption && value === allOption.value) return null
    return options.find((u) => u[valueKey] === value) || null
  }, [options, value, valueKey, allOption])

  const formatLabel = (u: User) => `${u.name} (${u.ir_id})${u.id === currentUserId ? ' (Me)' : ''}`

  const handleSelect = (newValue: string) => {
    onChange(newValue)
    setShowDropdown(false)
    setSearchInput('')
  }

  const closedLabel = allOption && value === allOption.value
    ? allOption.label
    : selected
      ? formatLabel(selected)
      : placeholder

  return (
    <div className={`relative ${className}`} ref={dropdownRef}>
      <button
        type="button"
        disabled={disabled}
        onClick={() => setShowDropdown(!showDropdown)}
        className="w-full px-3 py-2 border border-slate-300 dark:border-slate-600 rounded-lg text-left flex items-center justify-between bg-white dark:bg-slate-900 hover:bg-slate-50 dark:bg-slate-800 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <span className="text-slate-900 dark:text-white truncate">{closedLabel}</span>
        <ChevronDown size={18} className="text-slate-400 flex-shrink-0" />
      </button>

      {showDropdown && !disabled && (
        <div className="absolute top-full left-0 right-0 mt-1 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg shadow-lg z-10 max-h-48 overflow-y-auto">
          <div className="sticky top-0 bg-white dark:bg-slate-900 p-2 border-b border-slate-200 dark:border-slate-700">
            <input
              type="search"
              placeholder="Search by name or IR ID..."
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              aria-label={`Search ${label}`}
              className="input text-sm py-1"
              autoComplete="off"
            />
          </div>
          {allOption && (
            <button
              type="button"
              onClick={() => handleSelect(allOption.value)}
              className={`w-full px-3 py-2 text-left text-sm hover:bg-slate-100 dark:bg-slate-800 dark:hover:bg-slate-700 ${value === allOption.value ? 'bg-blue-50 text-blue-600 font-medium' : 'text-slate-900 dark:text-white'}`}
            >
              {allOption.label}
            </button>
          )}
          {filteredOptions.map((u) => (
            <button
              key={u.id}
              type="button"
              onClick={() => handleSelect(u[valueKey])}
              className={`w-full px-3 py-2 text-left text-sm hover:bg-slate-100 dark:bg-slate-800 dark:hover:bg-slate-700 border-t border-slate-100 dark:border-slate-700 ${value === u[valueKey] ? 'bg-blue-50 text-blue-600 font-medium' : 'text-slate-900 dark:text-white'}`}
            >
              <div className="font-medium">
                {u.name}
                {u.id === currentUserId && ' (Me)'}
              </div>
              <div className="text-xs text-slate-500 dark:text-slate-500">{u.ir_id}</div>
            </button>
          ))}
          {filteredOptions.length === 0 && (
            <div className="px-3 py-2 text-sm text-slate-500 dark:text-slate-500 text-center">No users found</div>
          )}
        </div>
      )}
    </div>
  )
}
