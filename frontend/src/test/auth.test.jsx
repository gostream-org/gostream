import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import App from '../app/App'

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

  it('shows the backend placeholder for valid input and clears it on editing', async () => {
    const user = openPage('/login')
    await user.type(screen.getByLabelText('Email address'), 'test@example.com')
    await user.type(screen.getByLabelText('Password', { exact: true }), 'example-password')
    await user.click(signIn())
    expect(screen.getByRole('status')).toHaveTextContent(
      'Sign-in will be available once the server is connected.',
    )
    await user.type(screen.getByLabelText('Password', { exact: true }), '!')
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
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
    await user.type(screen.getByLabelText('Password', { exact: true }), '!')
    expect(screen.getByLabelText('Confirm password')).toHaveAttribute('aria-invalid', 'false')
    await user.click(register())
    expect(screen.getByRole('status')).toHaveTextContent(
      'Registration is not available yet. No account has been created.',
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
    const user = openPage('/forgot-password')
    await user.type(screen.getByLabelText('Email address'), 'invalid-email')
    await user.click(screen.getByRole('button', { name: 'Send reset link' }))
    expect(screen.getByLabelText('Email address')).toHaveFocus()
    expect(screen.getByLabelText('Email address')).toHaveAccessibleDescription(
      'Please enter a valid email address.',
    )
    await user.clear(screen.getByLabelText('Email address'))
    await user.type(screen.getByLabelText('Email address'), 'test@example.com')
    await user.click(screen.getByRole('button', { name: 'Send reset link' }))
    await waitFor(() =>
      expect(screen.getByRole('status')).toHaveTextContent(
        'Password recovery is not available yet. No email has been sent.',
      ),
    )
  })
})
