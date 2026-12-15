import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api } from '../api/client'
import App from '../app/App'

const defaultAdapter = api.defaults.adapter

afterEach(() => {
  api.defaults.adapter = defaultAdapter
})

function mockApiResponse(status) {
  const request = vi.fn()
  api.defaults.adapter = async (config) => {
    request(
      api.getUri(config),
      config.method,
      config.headers.getContentType(),
      JSON.parse(config.data),
    )
    return { status, data: '', headers: {}, config }
  }
  return request
}

function openPage(path) {
  window.history.replaceState({}, '', path)
  const user = userEvent.setup()
  render(<App />)
  return user
}

async function fillRegistration(
  user,
  { password = 'example-password', confirmation = password } = {},
) {
  await user.type(screen.getByLabelText('Display name'), 'Test user')
  await user.type(screen.getByLabelText('Email address'), 'test@example.com')
  await user.type(screen.getByLabelText('Password', { exact: true }), password)
  await user.type(screen.getByLabelText('Confirm password'), confirmation)
}

const signIn = () => screen.getByRole('button', { name: 'Sign in', exact: true })
const register = () => screen.getByRole('button', { name: 'Create account', exact: true })

describe('Authentication navigation', () => {
  it('lets the user move from login to registration and back', async () => {
    const user = openPage('/login')
    await user.click(screen.getByRole('link', { name: 'Create an account' }))
    expect(await screen.findByRole('heading', { name: 'Create your account' })).toHaveFocus()
    expect(window.location.pathname).toBe('/register')
    expect(document.title).toBe('Create your account · GoStream')
    await user.click(screen.getByRole('link', { name: 'Sign in', exact: true }))
    expect(await screen.findByRole('button', { name: 'Sign in', exact: true })).toBeVisible()
    expect(window.location.pathname).toBe('/login')
    expect(document.title).toBe('Sign in · GoStream')
  })

  it('lets the user open recovery and return to login', async () => {
    const user = openPage('/login')
    await user.click(screen.getByRole('link', { name: 'Forgot password?' }))
    expect(await screen.findByRole('heading', { name: 'Forgot your password?' })).toHaveFocus()
    expect(window.location.pathname).toBe('/forgot-password')
    await user.click(screen.getByRole('link', { name: 'Back to sign in' }))
    expect(await screen.findByRole('button', { name: 'Sign in', exact: true })).toBeVisible()
    expect(window.location.pathname).toBe('/login')
  })
})

describe('Login', () => {
  it('validates empty inputs and focuses the first invalid field', async () => {
    const user = openPage('/login')
    await user.click(signIn())
    expect(screen.getByLabelText('Email address')).toHaveFocus()
    expect(screen.getByLabelText('Email address')).toHaveAccessibleDescription(
      'Please enter a valid email address.',
    )
    expect(screen.getByLabelText('Password', { exact: true })).toHaveAccessibleDescription(
      'Please enter your password.',
    )
    await user.type(screen.getByLabelText('Email address'), 'invalid-email')
    await user.click(signIn())
    expect(screen.getByLabelText('Email address')).toHaveAttribute('aria-invalid', 'true')
  })

  it('toggles password visibility without submitting', async () => {
    const user = openPage('/login')
    const password = screen.getByLabelText('Password', { exact: true })
    await user.type(password, 'example-password')
    await user.click(screen.getByRole('button', { name: 'Show password' }))
    expect(password).toHaveAttribute('type', 'text')
    expect(password).toHaveValue('example-password')
    await user.click(screen.getByRole('button', { name: 'Hide password' }))
    expect(password).toHaveAttribute('type', 'password')
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('sends credentials to the login API and confirms success', async () => {
    const request = mockApiResponse(204)
    const user = openPage('/login')
    await user.type(screen.getByLabelText('Email address'), 'test@example.com')
    await user.type(screen.getByLabelText('Password', { exact: true }), 'example-password')
    await user.click(signIn())
    expect(await screen.findByText('Signed in successfully.')).toBeVisible()
    expect(request).toHaveBeenCalledExactlyOnceWith('/api/auth/login', 'post', 'application/json', {
      email: 'test@example.com',
      password: 'example-password',
    })
    await user.type(screen.getByLabelText('Password', { exact: true }), '!')
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('shows an error when the API rejects the credentials', async () => {
    mockApiResponse(401)
    const user = openPage('/login')
    await user.type(screen.getByLabelText('Email address'), 'test@example.com')
    await user.type(screen.getByLabelText('Password', { exact: true }), 'example-password')
    await user.click(signIn())
    expect(await screen.findByText('Email or password is incorrect.')).toBeVisible()
    expect(signIn()).toBeEnabled()
  })
})

describe('Registration', () => {
  it('rejects empty fields and focuses the display name', async () => {
    const user = openPage('/register')
    await user.click(register())
    expect(screen.getByLabelText('Display name')).toHaveFocus()
    for (const label of ['Display name', 'Email address', 'Password', 'Confirm password']) {
      expect(screen.getByLabelText(label, { exact: true })).toHaveAttribute('aria-invalid', 'true')
    }
  })

  it('rejects whitespace-only names and short passwords', async () => {
    const user = openPage('/register')
    await fillRegistration(user, { password: 'short' })
    await user.clear(screen.getByLabelText('Display name'))
    await user.type(screen.getByLabelText('Display name'), '   ')
    await user.click(register())
    expect(screen.getByLabelText('Display name')).toHaveAccessibleDescription(
      'Please enter your display name.',
    )
    expect(screen.getByLabelText('Password', { exact: true })).toHaveAttribute(
      'aria-invalid',
      'true',
    )
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('rejects mismatched passwords and allows correction by editing the password', async () => {
    const request = mockApiResponse(201)
    const user = openPage('/register')
    await fillRegistration(user, {
      password: 'example-password',
      confirmation: 'example-password!',
    })
    await user.click(register())
    expect(screen.getByLabelText('Confirm password')).toHaveFocus()
    expect(screen.getByLabelText('Confirm password')).toHaveAccessibleDescription(
      'Passwords do not match.',
    )
    expect(request).not.toHaveBeenCalled()
    await user.type(screen.getByLabelText('Password', { exact: true }), '!')
    expect(screen.getByLabelText('Confirm password')).toHaveAttribute('aria-invalid', 'false')
    await user.click(register())
    expect(await screen.findByText('Account created. You can now sign in.')).toBeVisible()
    expect(request).toHaveBeenCalledExactlyOnceWith(
      '/api/auth/register',
      'post',
      'application/json',
      {
        displayName: 'Test user',
        email: 'test@example.com',
        password: 'example-password!',
      },
    )
  })

  it('toggles both passwords without submitting', async () => {
    const user = openPage('/register')
    await user.click(screen.getByRole('checkbox', { name: 'Show passwords' }))
    for (const label of ['Password', 'Confirm password']) {
      expect(screen.getByLabelText(label, { exact: true })).toHaveAttribute('type', 'text')
    }
    await user.click(screen.getByRole('checkbox', { name: 'Show passwords' }))
    expect(screen.getByLabelText('Confirm password')).toHaveAttribute('type', 'password')
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })
})

describe('Password recovery', () => {
  it('rejects invalid email and permits a corrected address', async () => {
    const request = mockApiResponse(202)
    const user = openPage('/forgot-password')
    await user.type(screen.getByLabelText('Email address'), 'invalid-email')
    await user.click(screen.getByRole('button', { name: 'Send reset link' }))
    expect(screen.getByLabelText('Email address')).toHaveFocus()
    expect(screen.getByLabelText('Email address')).toHaveAccessibleDescription(
      'Please enter a valid email address.',
    )
    expect(request).not.toHaveBeenCalled()
    await user.clear(screen.getByLabelText('Email address'))
    await user.type(screen.getByLabelText('Email address'), 'test@example.com')
    await user.click(screen.getByRole('button', { name: 'Send reset link' }))
    expect(
      await screen.findByText(
        'If an account exists for this address, you’ll receive a password reset link.',
      ),
    ).toBeVisible()
    expect(request).toHaveBeenCalledExactlyOnceWith(
      '/api/auth/forgot-password',
      'post',
      'application/json',
      { email: 'test@example.com' },
    )
  })
})
