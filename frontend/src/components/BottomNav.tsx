import { Link, useLocation } from 'react-router-dom'
import { Home, Clock, TrendingUp, Menu } from 'lucide-react'

interface BottomNavProps {
  isMenuOpen: boolean
  onMenuToggle: () => void
}

const items = [
  { href: '/dashboard', label: 'Home', icon: Home },
  { href: '/daily-updates', label: 'Daily', icon: Clock },
  { href: '/pipeline-updates', label: 'Pipeline', icon: TrendingUp },
]

export const BottomNav = ({ isMenuOpen, onMenuToggle }: BottomNavProps) => {
  const location = useLocation()
  const isActive = (href: string) => location.pathname === href

  return (
    <nav
      aria-label="Mobile navigation"
      className="hidden max-[599px]:grid fixed bottom-0 left-0 right-0 z-30 grid-cols-4 bg-white dark:bg-slate-900 border-t border-slate-200 dark:border-slate-700 pb-[env(safe-area-inset-bottom)]"
    >
      {items.map(({ href, label, icon: Icon }) => (
        <Link
          key={href}
          to={href}
          className={`flex flex-col items-center justify-center gap-0.5 py-2 text-xs font-medium ${
            isActive(href) ? 'text-blue-600 dark:text-blue-400' : 'text-slate-500 dark:text-slate-400'
          }`}
        >
          <Icon size={20} />
          {label}
        </Link>
      ))}
      <button
        onClick={onMenuToggle}
        className={`flex flex-col items-center justify-center gap-0.5 py-2 text-xs font-medium ${
          isMenuOpen ? 'text-blue-600 dark:text-blue-400' : 'text-slate-500 dark:text-slate-400'
        }`}
      >
        <Menu size={20} />
        Menu
      </button>
    </nav>
  )
}
