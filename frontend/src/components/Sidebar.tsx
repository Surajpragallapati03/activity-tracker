import { Link, useLocation } from 'react-router-dom'
import { LayoutDashboard, Users, FileText, Calendar, CheckCircle, TrendingUp, Bookmark, BarChart3, Clock, X } from 'lucide-react'

interface SidebarProps {
  isOpen: boolean
  onClose: () => void
}

const mainItems = [
  { href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { href: '/users', label: 'Users', icon: Users },
  { href: '/infos', label: 'Infos', icon: FileText },
  { href: '/daily-updates', label: 'Daily Updates', icon: Clock },
  { href: '/plan-scheduler', label: 'Plan Scheduler', icon: Calendar },
  { href: '/pipeline-updates', label: 'Pipeline Updates', icon: TrendingUp },
  { href: '/kiv', label: 'KIV', icon: Bookmark },
  { href: '/reports', label: 'Reports', icon: BarChart3 },
]

const activityItems = [
  { href: '/invites', label: 'Invites', icon: Calendar },
  { href: '/plans', label: 'Plans', icon: CheckCircle },
]

export const Sidebar = ({ isOpen, onClose }: SidebarProps) => {
  const location = useLocation()
  const isActive = (href: string) => location.pathname === href

  const NavLink = ({ href, label, icon: Icon }: { href: string; label: string; icon: any }) => (
    <Link to={href} onClick={onClose} className={`nav-link ${isActive(href) ? 'active' : ''}`}>
      <Icon size={20} />
      <span>{label}</span>
    </Link>
  )

  return (
    <>
      {/* Drawer shade, mobile/tablet only */}
      {isOpen && (
        <button
          onClick={onClose}
          aria-label="Close menu"
          className="fixed inset-0 bg-black/50 z-40 min-[1150px]:hidden"
        />
      )}

      <aside
        className={`fixed inset-y-0 left-0 z-50 w-[min(290px,86vw)] bg-white dark:bg-slate-900 border-r border-slate-200 dark:border-slate-700 overflow-y-auto transition-transform duration-200 ${
          isOpen ? 'translate-x-0' : '-translate-x-full'
        } min-[1150px]:static min-[1150px]:z-auto min-[1150px]:sticky min-[1150px]:top-0 min-[1150px]:h-dvh min-[1150px]:w-56 min-[1150px]:translate-x-0 min-[1150px]:shrink-0`}
      >
        <div className="flex items-center justify-between p-4 border-b border-slate-200 dark:border-slate-700 min-[1150px]:justify-start min-[1150px]:gap-2">
          <span className="text-sm font-semibold text-slate-900 dark:text-white">Activity Tracker</span>
          <button
            onClick={onClose}
            className="p-1 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-colors text-slate-600 dark:text-slate-400 min-[1150px]:hidden"
            aria-label="Close menu"
          >
            <X size={20} />
          </button>
        </div>

        <nav className="p-4 space-y-1">
          {mainItems.map((item) => (
            <NavLink key={item.href} {...item} />
          ))}

          <div className="mt-6 pt-6 border-t border-slate-200 dark:border-slate-700">
            <div className="px-4 pb-2 text-xs font-bold uppercase tracking-wide text-slate-500 dark:text-slate-400">
              Activities
            </div>
            <div className="space-y-1">
              {activityItems.map((item) => (
                <NavLink key={item.href} {...item} />
              ))}
            </div>
          </div>
        </nav>
      </aside>
    </>
  )
}
