import { createContext, useContext, useEffect, useState } from 'react'
import { api } from './api'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(undefined)

  useEffect(() => {
    if (window.location.pathname === '/admin/login') {
      setUser(null)
      return
    }
    api.get('/admin/me')
      .then((u) => setUser(u || null))
      .catch(() => setUser(null))
  }, [])

  const login = async (username, password) => {
    const u = await api.post('/admin/login', { username, password })
    setUser(u)
    return u
  }

  const logout = async () => {
    try { await api.post('/admin/logout') } catch { /* ignore */ }
    setUser(null)
  }

  return (
    <AuthContext.Provider value={{ user, setUser, login, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  return useContext(AuthContext)
}
