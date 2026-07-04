// Base API client. All requests go through here so auth headers are applied once.
import { getToken } from '../store/auth'

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken()
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> ?? {}),
  }
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(`/api/v1${path}`, { ...options, headers })

  // 204 No Content has no body — don't try to parse it.
  if (res.status === 204) return undefined as T

  const data = await res.json()
  if (!res.ok) throw new Error(data.error ?? 'request failed')
  return data
}

export const api = {
  get:    <T>(path: string)              => request<T>(path),
  post:   <T>(path: string, body: unknown) => request<T>(path, { method: 'POST',   body: JSON.stringify(body) }),
  delete: <T>(path: string)              => request<T>(path, { method: 'DELETE' }),
}
