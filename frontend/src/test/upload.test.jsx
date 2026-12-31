import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { api } from '../api/client'
import App from '../app/App'

afterEach(() => vi.restoreAllMocks())

function open(status = 200) {
  window.history.replaceState({}, '', '/upload')
  vi.spyOn(api, 'get').mockResolvedValue({ status, data: { displayName: 'Alex' } })
  render(<App />)
}

async function fill() {
  const user = userEvent.setup()
  await user.type(await screen.findByLabelText(/Title/), 'My video')
  await user.type(screen.getByLabelText(/Category/), 'Education')
  await user.upload(
    screen.getByLabelText(/Video file/),
    new File(['video'], 'test.mp4', { type: 'video/mp4' }),
  )
  await user.upload(
    screen.getByLabelText(/Thumbnail/),
    new File(['image'], 'thumbnail.jpg', { type: 'image/jpeg' }),
  )
  expect(screen.getByLabelText(/Video file/).files).toHaveLength(1)
  expect(screen.getByLabelText(/Thumbnail/).files).toHaveLength(1)
  return user
}

it('requires a session before showing the upload form', async () => {
  open(401)
  expect(await screen.findByRole('link', { name: 'Sign in' })).toHaveAttribute(
    'href',
    '/api/auth/login',
  )
  expect(screen.queryByLabelText(/Video file/)).not.toBeInTheDocument()
})

it('sends multipart data and waits for server confirmation after reaching 100%', async () => {
  let finish
  const post = vi.spyOn(api, 'post').mockImplementation((_url, _form, config) => {
    config.onUploadProgress({ loaded: 100, total: 100 })
    return new Promise((resolve) => {
      finish = resolve
    })
  })
  open()
  await fill()
  // jsdom file-input validity does not reflect user-event's FileList.
  fireEvent.submit(screen.getByRole('form', { name: 'Upload a video' }))
  expect(await screen.findByText('Saving your video…')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Uploading…' })).toBeDisabled()
  const [url, form, options] = post.mock.calls[0]
  expect(url).toBe('/v1/videos')
  expect(form.get('title')).toBe('My video')
  expect(form.get('category')).toBe('Education')
  expect(form.get('video').name).toBe('test.mp4')
  expect(form.get('thumbnail').name).toBe('thumbnail.jpg')
  expect(options.timeout).toBe(610_000)
  await act(async () =>
    finish({ data: { id: 'video-123', title: 'My video', status: 'UPLOADED' } }),
  )
  expect(await screen.findByText('Your video has been saved.')).toBeInTheDocument()
  expect(screen.getByText('video-123')).toBeInTheDocument()
})

it('keeps form data and reports an expired session', async () => {
  vi.spyOn(api, 'post').mockRejectedValue({ response: { status: 401 } })
  open()
  await fill()
  // jsdom file-input validity does not reflect user-event's FileList.
  fireEvent.submit(screen.getByRole('form', { name: 'Upload a video' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Your session has expired')
  expect(screen.getByLabelText(/Title/)).toHaveValue('My video')
  expect(screen.getByRole('button', { name: 'Upload video' })).toBeEnabled()
})
