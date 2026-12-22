import { api } from './client'

export async function currentUser() {
  const response = await api.get('/v1/users/me', {
    validateStatus: (status) => status === 200 || status === 401,
  })
  return response.status === 401 ? null : response.data
}

export function signOut() {
  return api.post('/auth/logout')
}
