import { api } from './client'

async function submit(path, payload, expectedStatus, errorMessages) {
  let response
  try {
    response = await api.post(path, payload, { validateStatus: () => true })
  } catch {
    throw new Error('Could not reach the server. Please try again.')
  }

  if (response.status === expectedStatus) return

  const message =
    errorMessages[response.status] ||
    {
      422: 'The server rejected the submitted details. Please check them and try again.',
      429: 'Too many requests. Please try again later.',
    }[response.status] ||
    'The service is temporarily unavailable. Please try again later.'
  throw new Error(message)
}

export function signIn({ email, password }) {
  return submit('/auth/login', { email, password }, 204, {
    401: 'Email or password is incorrect.',
  })
}

export function registerAccount({ displayName, email, password }) {
  return submit('/auth/register', { displayName, email, password }, 201, {
    409: 'An account with this email already exists.',
  })
}

export function requestPasswordReset({ email }) {
  return submit('/auth/forgot-password', { email }, 202, {})
}
