'use client'

import { createContext, useContext, useEffect, useState, ReactNode } from 'react'
import { api } from '@/lib/api'
import toast from 'react-hot-toast'

interface User {
  id: number
  email: string
  first_name: string
  last_name: string
  subscription_tier: 'free' | 'pro' | 'enterprise'
  subscription_status?: string
  connected_accounts_limit: number
  sync_frequency_minutes: number
  created_at: string
  updated_at: string
  twitter_accounts?: TwitterAccount[]
}

interface TwitterAccount {
  id: number
  user_id: number
  twitter_id: string
  username: string
  display_name: string
  profile_image_url: string
  is_source_account: boolean
  last_sync_at?: string
  sync_enabled: boolean
  created_at: string
  updated_at: string
}

interface AuthContextType {
  user: User | null
  token: string | null
  loading: boolean
  login: (email: string, password: string) => Promise<void>
  register: (email: string, password: string, firstName: string, lastName: string) => Promise<void>
  logout: () => void
  refreshUser: () => Promise<void>
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function useAuth() {
  const context = useContext(AuthContext)
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}

interface AuthProviderProps {
  children: ReactNode
}

export function AuthProvider({ children }: AuthProviderProps) {
  const [user, setUser] = useState<User | null>(null)
  const [token, setToken] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    // Check for stored token on mount
    const storedToken = localStorage.getItem('auth_token')
    if (storedToken) {
      setToken(storedToken)
      api.setAuthToken(storedToken)
      refreshUser()
    } else {
      setLoading(false)
    }
  }, [])

  const login = async (email: string, password: string) => {
    try {
      setLoading(true)
      const response = await api.post('/auth/login', { email, password })
      const { token: authToken, user: userData } = response.data
      
      setToken(authToken)
      setUser(userData)
      
      localStorage.setItem('auth_token', authToken)
      api.setAuthToken(authToken)
      
      toast.success('Welcome back!')
    } catch (error: any) {
      const message = error.response?.data?.error || 'Login failed'
      toast.error(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const register = async (email: string, password: string, firstName: string, lastName: string) => {
    try {
      setLoading(true)
      const response = await api.post('/auth/register', {
        email,
        password,
        first_name: firstName,
        last_name: lastName,
      })
      const { token: authToken, user: userData } = response.data
      
      setToken(authToken)
      setUser(userData)
      
      localStorage.setItem('auth_token', authToken)
      api.setAuthToken(authToken)
      
      toast.success('Account created successfully!')
    } catch (error: any) {
      const message = error.response?.data?.error || 'Registration failed'
      toast.error(message)
      throw error
    } finally {
      setLoading(false)
    }
  }

  const logout = () => {
    setUser(null)
    setToken(null)
    localStorage.removeItem('auth_token')
    api.removeAuthToken()
    toast.success('Logged out successfully')
  }

  const refreshUser = async () => {
    try {
      const response = await api.get('/user/profile')
      setUser(response.data.user)
    } catch (error: any) {
      // If token is invalid, clear auth state
      if (error.response?.status === 401) {
        logout()
      }
    } finally {
      setLoading(false)
    }
  }

  const value: AuthContextType = {
    user,
    token,
    loading,
    login,
    register,
    logout,
    refreshUser,
  }

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  )
}