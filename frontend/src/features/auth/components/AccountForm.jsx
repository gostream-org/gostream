import { useState } from 'react'
import './LoginForm.css'

export default function AccountForm({ mode }) {
  const registering = mode === 'register'
  const [errors, setErrors] = useState({})
  const [message, setMessage] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const fields = [
    ...(registering
      ? [
          {
            name: 'displayName',
            label: 'Display name',
            type: 'text',
            autoComplete: 'nickname',
            placeholder: 'Your name',
            maxLength: 80,
          },
        ]
      : []),
    {
      name: 'email',
      label: 'Email address',
      type: 'email',
      autoComplete: 'email',
      placeholder: 'you@example.com',
    },
    ...(registering
      ? [
          {
            name: 'password',
            label: 'Password',
            type: showPassword ? 'text' : 'password',
            autoComplete: 'new-password',
            placeholder: 'Create a password',
          },
          {
            name: 'confirmPassword',
            label: 'Confirm password',
            type: showPassword ? 'text' : 'password',
            autoComplete: 'new-password',
            placeholder: 'Repeat your password',
          },
        ]
      : []),
  ]

  function handleSubmit(event) {
    event.preventDefault()
    const values = Object.fromEntries(new FormData(event.currentTarget))
    const next = {}
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(values.email.trim()))
      next.email = 'Please enter a valid email address.'
    if (registering) {
      if (!values.displayName.trim()) next.displayName = 'Please enter your display name.'
      if (values.password.length < 8) next.password = 'Use at least 8 characters.'
      if (!values.confirmPassword) next.confirmPassword = 'Please confirm your password.'
      else if (values.password !== values.confirmPassword)
        next.confirmPassword = 'Passwords do not match.'
    }
    setErrors(next)
    setMessage('')
    const firstInvalid = fields.find((field) => next[field.name])
    if (firstInvalid) {
      event.currentTarget.elements.namedItem(firstInvalid.name).focus()
      return
    }
    setMessage(
      registering
        ? 'Registration is not available yet. No account has been created.'
        : 'Password recovery is not available yet. No email has been sent.',
    )
  }

  function clearFeedback(event) {
    const { name } = event.target
    setErrors((previous) => ({
      ...previous,
      [name]: undefined,
      ...(name === 'password' ? { confirmPassword: undefined } : {}),
    }))
    setMessage('')
  }

  return (
    <form className="login-form" onSubmit={handleSubmit} noValidate>
      {fields.map((field) => (
        <div className="form-field" key={field.name}>
          <label htmlFor={field.name}>{field.label}</label>
          <input
            id={field.name}
            name={field.name}
            type={field.type}
            autoComplete={field.autoComplete}
            placeholder={field.placeholder}
            maxLength={field.maxLength}
            required
            onChange={clearFeedback}
            aria-invalid={Boolean(errors[field.name])}
            aria-describedby={
              [
                field.name === 'password' && 'password-hint',
                errors[field.name] && `${field.name}-error`,
              ]
                .filter(Boolean)
                .join(' ') || undefined
            }
          />
          {field.name === 'password' && (
            <p className="field-hint" id="password-hint">
              Use at least 8 characters.
            </p>
          )}
          {errors[field.name] && (
            <p className="field-error" id={`${field.name}-error`}>
              {errors[field.name]}
            </p>
          )}
        </div>
      ))}
      {registering && (
        <label className="show-password">
          <input
            type="checkbox"
            checked={showPassword}
            onChange={(event) => setShowPassword(event.target.checked)}
          />
          Show passwords
        </label>
      )}
      <button className="login-submit" type="submit">
        {registering ? 'Create account' : 'Send reset link'} <span aria-hidden="true">→</span>
      </button>
      <div role="status" aria-live="polite">
        {message && <p className="form-message">{message}</p>}
      </div>
    </form>
  )
}
