import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { api } from '../api/client'
import App from '../app/App'

afterEach(() => vi.restoreAllMocks())

function open(path, status) {
  window.history.replaceState({}, '', path)
  vi.spyOn(api, 'get').mockResolvedValue({
    status,
    data: {
      id: 'be329b0c-39d5-47cb-bcd2-44d26ef02235',
      displayName: 'Alex',
      email: 'alex@example.org',
      uploads: [],
    },
  })
  render(<App />)
}

it.each(['/login', '/register'])('uses browser redirects on %s', async (path) => {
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
  open('/login', 200)
  vi.spyOn(api, 'post').mockResolvedValue({ status: 204 })
  expect(await screen.findByText('Welcome, Alex')).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: /Sign out/ }))
  expect(api.post).toHaveBeenCalledWith('/auth/logout')
  expect(await screen.findByRole('link', { name: 'Sign in' })).toBeInTheDocument()
})

it('keeps the profile when logout fails', async () => {
  open('/login', 200)
  vi.spyOn(api, 'post').mockRejectedValue(new Error())
  await userEvent.click(await screen.findByRole('button', { name: /Sign out/ }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Sign out failed')
  expect(screen.getByText('Welcome, Alex')).toBeInTheDocument()
})

it('reports failed callbacks', async () => {
  open('/login?error=login', 401)
  expect(await screen.findByRole('alert')).toHaveTextContent('Sign in failed')
})

it('shows the empty home feed and sign-in options for guests', async () => {
  open('/', 401)
  expect(screen.getByRole('heading', { name: 'Explore' })).toBeInTheDocument()
  expect(screen.getByText('No videos found')).toBeInTheDocument()
  const account = screen.getByRole('button', { name: 'Account' })
  await waitFor(() => expect(account).toBeEnabled())
  await userEvent.click(account)
  expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/api/auth/login')
  expect(screen.getByRole('link', { name: 'Create an account' })).toHaveAttribute(
    'href',
    '/api/auth/register',
  )
})

it('allows signing out from the profile page', async () => {
  open('/', 200)
  vi.spyOn(api, 'post').mockResolvedValue({ status: 204 })
  const account = screen.getByRole('button', { name: 'Account' })
  await waitFor(() => expect(account).toBeEnabled())
  await userEvent.click(account)
  expect(await screen.findByText('Alex')).toBeInTheDocument()
  expect(screen.getByText('alex@example.org')).toBeInTheDocument()
  expect(await screen.findByText(/haven’t uploaded/)).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Sign out' }))
  expect(api.post).toHaveBeenCalledWith('/auth/logout')
  expect(await screen.findByText('Explore')).toBeInTheDocument()
  expect(window.location.pathname).toBe('/')
})

it('loads uploads only when opening the profile', async () => {
  open('/', 200)
  const account = screen.getByRole('button', { name: 'Account' })
  await waitFor(() => expect(account).toBeEnabled())
  expect(api.get).toHaveBeenCalledTimes(1)
  api.get.mockResolvedValueOnce({
    status: 200,
    data: { id: 'be329b0c-39d5-47cb-bcd2-44d26ef02235', uploads: [{ id: 2, title: 'Weekend' }] },
  })
  await userEvent.click(account)
  expect(await screen.findByText('Weekend')).toBeInTheDocument()
  expect(api.get).toHaveBeenLastCalledWith(
    '/v1/users/me',
    expect.objectContaining({ params: { include: 'uploads' } }),
  )
  expect(window.location.pathname).toBe('/profile')
  expect(screen.getByRole('main', { name: 'My profile' })).toBeInTheDocument()
  expect(screen.queryByText('Explore')).not.toBeInTheDocument()
  await userEvent.click(screen.getByRole('link', { name: 'Home' }))
  expect(screen.queryByRole('main', { name: 'My profile' })).not.toBeInTheDocument()
  api.get.mockRejectedValueOnce(new Error())
  await userEvent.click(account)
  expect(await screen.findByRole('alert')).toHaveTextContent('Couldn’t load your videos')
})

it('returns to guest options when the session expires before opening the profile', async () => {
  open('/', 200)
  const account = screen.getByRole('button', { name: 'Account' })
  await waitFor(() => expect(account).toBeEnabled())
  api.get.mockResolvedValueOnce({ status: 401 })
  await userEvent.click(account)
  await waitFor(() => expect(window.location.pathname).toBe('/'))
  await userEvent.click(account)
  expect(await screen.findByRole('link', { name: 'Sign in' })).toBeInTheDocument()
  expect(screen.queryByText('alex@example.org')).not.toBeInTheDocument()
})

it('keeps the shared theme and navigation when searching from the profile', async () => {
  open('/profile', 200)
  expect(await screen.findByRole('main', { name: 'My profile' })).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Switch theme' }))
  const search = screen.getByRole('textbox', { name: 'Search videos or channels' })
  await userEvent.type(search, 'Weekend{Enter}')
  expect(
    await screen.findByRole('heading', { name: 'Search results for “Weekend”' }),
  ).toBeInTheDocument()
  expect(screen.getByText('Dark mode')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'Home' })).toHaveAttribute('aria-current', 'page')
  await userEvent.click(screen.getByRole('link', { name: 'Home' }))
  expect(search).toHaveValue('')
  expect(screen.getByText('Explore')).toBeInTheDocument()
})

it('saves the GoStream display name and delegates email and password changes to Keycloak', async () => {
  open('/profile', 200)
  vi.spyOn(api, 'patch').mockResolvedValue({ data: { displayName: 'Ania' } })
  const field = await screen.findByLabelText('Display name')
  const save = screen.getByRole('button', { name: 'Save' })
  expect(save).toBeDisabled()
  await userEvent.clear(field)
  expect(save).toBeDisabled()
  await userEvent.type(field, ' Ania ')
  await userEvent.click(save)
  expect(api.patch).toHaveBeenCalledWith('/v1/users/me', { displayName: 'Ania' })
  expect(await screen.findByRole('heading', { name: 'Ania' })).toBeInTheDocument()
  expect(screen.getByText('alex@example.org')).toBeInTheDocument()
  for (const setting of ['email', 'password']) {
    const form = screen.getByRole('button', { name: 'Change ' + setting }).closest('form')
    expect(form).toHaveAttribute('method', 'post')
    expect(form).toHaveAttribute('action', '/api/auth/' + setting)
    expect(form.querySelector('input')).toBeNull()
  }
})

it('preserves the current name when the server rejects an edit', async () => {
  open('/profile', 200)
  vi.spyOn(api, 'patch').mockRejectedValue(new Error())
  const field = await screen.findByLabelText('Display name')
  await userEvent.type(field, 'a')
  await userEvent.click(screen.getByRole('button', { name: 'Save' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Couldn’t save')
  expect(screen.getByRole('heading', { name: 'Alex' })).toBeInTheDocument()
})
