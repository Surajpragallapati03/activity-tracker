import type { ReactNode } from 'react'
import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useAuth } from '../hooks/useAuth'
import { Header } from '../components/Header'
import { Sidebar } from '../components/Sidebar'
import { BottomNav } from '../components/BottomNav'
import { PasswordChangeModal } from '../components/PasswordChangeModal'
import api from '../services/api'
import type { User } from '../types/auth'

interface DashboardLayoutProps {
  children: ReactNode
  onProfileClick?: () => void
}

export const DashboardLayout = ({ children, onProfileClick }: DashboardLayoutProps) => {
  const { user } = useAuth()
  const [isMenuOpen, setIsMenuOpen] = useState(false)
  const [isPasswordOpen, setIsPasswordOpen] = useState(false)

  const { data: currentUserProfile } = useQuery({
    queryKey: ['users', user?.id],
    queryFn: async () => {
      if (!user?.id) return null
      const res = await api.get<User>(`/users/${user.id}`)
      return res.data
    },
    enabled: !!user?.id,
  })

  const displayUser = currentUserProfile || user

  return (
    <div className="min-h-dvh bg-slate-50 dark:bg-slate-950 min-[1150px]:flex">
      <Sidebar isOpen={isMenuOpen} onClose={() => setIsMenuOpen(false)} />

      <div className="min-w-0 flex-1">
        <Header
          onProfileClick={onProfileClick}
          onPasswordClick={() => setIsPasswordOpen(true)}
          onMenuToggle={() => setIsMenuOpen(!isMenuOpen)}
        />
        <main className="p-4 sm:p-6 lg:p-8 max-[599px]:pb-24">
          <div className="max-w-7xl mx-auto">{children}</div>
        </main>
      </div>

      <BottomNav isMenuOpen={isMenuOpen} onMenuToggle={() => setIsMenuOpen(!isMenuOpen)} />

      {isPasswordOpen && (
        <PasswordChangeModal
          hasPassword={displayUser?.has_password ?? user?.has_password ?? false}
          onClose={() => setIsPasswordOpen(false)}
        />
      )}
    </div>
  )
}
