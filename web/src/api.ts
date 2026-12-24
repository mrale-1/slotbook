import { ref } from 'vue'

export interface User {
  firstName: string
  lastName: string
  phone: string
}

export interface Workday {
  day: number
  start: number
  end: number
}

export interface Calendar {
  business: string
  slug: string
  capacity: number
  hours: Workday[]
}

export interface Session {
  user: User | null
  calendar: Calendar | null
}

export const session = ref<Session>({ user: null, calendar: null })
// Cookies are shared between tabs. Never submit the previous account's form after a switch.
const sessionChanges = new BroadcastChannel('slotbook-session')
sessionChanges.onmessage = () => location.reload()

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

export async function api<T = void>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const res = await fetch('/api' + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(15000),
  })
  if (res.status === 204) {
    if (path === '/session') sessionChanges.postMessage(null)
    return undefined as T
  }
  const data = await res.json()
  if (!res.ok) {
    if (res.status === 401) session.value = { user: null, calendar: null }
    throw new ApiError(res.status, data.error)
  }
  return data
}

export function message(err: unknown) {
  return err instanceof ApiError ? err.message : 'Проверьте подключение и попробуйте ещё раз.'
}

export const getSession = () => api<Session>('/me')
