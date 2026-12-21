import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { api } from '../api/client'
import App from '../app/App'

afterEach(() => vi.restoreAllMocks())

function open(path, status) {
  window.history.replaceState({}, '', path)
  vi.spyOn(api, 'get').mockResolvedValue({ status, data: { displayName: 'Alex' } })
  render(<App />)
}

it.each(['/', '/login', '/register'])('uses browser redirects on %s', async (path) => {
  open(path, 401)
  expect(await screen.findByRole('link', { name: 'Sign in' })).toHaveAttribute(
    'href',
    '/api/auth/login',
  )
  expect(screen.getByRole('link', { name: 'Create an account' })).toHaveAttribute(
    'href',
    '/api/auth/register',
  )
  expect(screen.queryByLabelText(/password/i)).not.toBeInTheDocument()
  expect(api.get).toHaveBeenCalledWith('/v1/users/me', expect.anything())
})

it('removes the profile after logout', async () => {
  open('/', 200)
  vi.spyOn(api, 'post').mockResolvedValue({ status: 204 })
  expect(await screen.findByText('Welcome, Alex')).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: /Sign out/ }))
  expect(api.post).toHaveBeenCalledWith('/auth/logout')
  expect(await screen.findByRole('link', { name: 'Sign in' })).toBeInTheDocument()
})

it('keeps the profile when logout fails', async () => {
  open('/', 200)
  vi.spyOn(api, 'post').mockRejectedValue(new Error())
  await userEvent.click(await screen.findByRole('button', { name: /Sign out/ }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Sign out failed')
  expect(screen.getByText('Welcome, Alex')).toBeInTheDocument()
})

it('reports failed callbacks', async () => {
  open('/login?error=login', 401)
  expect(await screen.findByRole('alert')).toHaveTextContent('Sign in failed')
})
