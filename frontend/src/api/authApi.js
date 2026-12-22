import { api } from './client'

export async function currentUser({ includeUploads = false, signal } = {}) {
  const response = await api.get('/v1/users/me', {
    signal,
    params: includeUploads ? { include: 'uploads' } : undefined,
    validateStatus: (status) => status === 200 || status === 401,
  })
  return response.status === 401 ? null : response.data
}

export function signOut() {
  return api.post('/auth/logout')
}

export async function updateDisplayName(displayName) {
  const { data } = await api.patch('/v1/users/me', { displayName })
  return data.displayName
}
