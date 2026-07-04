import { api } from './client'
import { setAuth } from '../store/auth'
import type { User } from '../types'

interface AuthResponse { token: string; user: User }

export async function register(email: string, password: string, name: string): Promise<User> {
  const res = await api.post<AuthResponse>('/auth/register', { email, password, name })
  setAuth(res.token, res.user)
  return res.user
}

export async function login(email: string, password: string): Promise<User> {
  const res = await api.post<AuthResponse>('/auth/login', { email, password })
  setAuth(res.token, res.user)
  return res.user
}
