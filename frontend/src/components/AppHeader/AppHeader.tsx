'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { useAuth } from '@/context/AuthContext'
import styles from './AppHeader.module.scss'

const NAV_ITEMS = [
  { href: '/app/profile/settings', label: 'Meu Perfil' },
  { href: '/app/jobs', label: 'Vagas & Matches' },
  { href: '/app/company', label: 'Minha Empresa' },
]

export default function AppHeader() {
  const { user, logout } = useAuth()
  const pathname = usePathname()

  if (!user) return null

  return (
    <header className={styles.header}>
      <div className={styles.headerContainer}>
        <div className={styles.userInfo}>
          {user.avatar_url ? (
            <img src={user.avatar_url} alt="avatar" className={styles.avatar} />
          ) : (
            <div className={styles.avatarPlaceholder}>{user.first_name[0]}</div>
          )}
          <div>
            <h2 className={styles.userName}>{user.first_name} {user.last_name}</h2>
            <p className={styles.userEmail}>{user.email}</p>
          </div>
        </div>

        <nav className={styles.nav}>
          {NAV_ITEMS.map(item => (
            <Link
              key={item.href}
              href={item.href}
              className={pathname.startsWith(item.href) ? styles.navLinkActive : styles.navLink}
            >
              {item.label}
            </Link>
          ))}
        </nav>

        <button className={styles.logoutBtn} onClick={logout}>
          Sair da Conta
        </button>
      </div>
    </header>
  )
}
