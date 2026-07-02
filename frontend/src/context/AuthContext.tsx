'use client'

import { createContext, useContext, useEffect, useState, ReactNode } from 'react'
import { getMe, loginUser, logoutUser, LoginPayload, UserProfile } from '@/services/auth'
import { useRouter } from 'next/navigation'

interface AuthContextType {
  user: UserProfile | null
  loading: boolean
  login: (payload: LoginPayload) => Promise<UserProfile>
  logout: () => Promise<void>
  refreshUser: () => Promise<void>
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<UserProfile | null>(null)
  const [loading, setLoading] = useState(true)
  const router = useRouter()

  async function refreshUser() {
    try {
      const data = await getMe()
      setUser(data)
    } catch (err) {
      setUser(null)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    refreshUser()
  }, [])

  async function login(payload: LoginPayload): Promise<UserProfile> {
    setLoading(true)
    try {
      const data = await loginUser(payload)
      setUser(data)
      return data
    } catch (err) {
      setUser(null)
      throw err
    } finally {
      setLoading(false)
    }
  }


  async function logout() {
    setLoading(true)
    try {
      await logoutUser()
      setUser(null)
      router.push('/auth/login')
    } catch (err) {
      console.error('Logout failed:', err)
    } finally {
      setLoading(false)
    }
  }

  return (
    <AuthContext.Provider value={{ user, loading, login, logout, refreshUser }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}
