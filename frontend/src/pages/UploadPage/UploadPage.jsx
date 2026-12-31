import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { currentUser } from '../../api/authApi'
import { uploadVideo } from '../../api/videosApi'
import Brand from '../../shared/components/Brand'
import '../../app/layouts/AuthLayout.css'
import './UploadPage.css'

const MiB = 1024 * 1024
const errors = {
  400: 'Check the fields and file formats. Choose an MP4 or WebM video and a JPG, PNG or WebP thumbnail.',
  401: 'Your session has expired. Sign in again before uploading.',
  403: 'Upload could not be authorized. Open GoStream at localhost:3000 and sign in again.',
  413: 'The upload is too large. Video must be at most 512 MiB and thumbnail at most 5 MiB.',
  503: 'Upload service is unavailable. Please try again later.',
}

function fileSize(file) {
  return file ? `${(file.size / MiB).toFixed(2)} MiB` : ''
}

export default function UploadPage() {
  const [profile, setProfile] = useState()
  const [sessionError, setSessionError] = useState(false)
  const [video, setVideo] = useState(null)
  const [thumbnail, setThumbnail] = useState(null)
  const [busy, setBusy] = useState(false)
  const [progress, setProgress] = useState(0)
  const [error, setError] = useState('')
  const [result, setResult] = useState(null)
  const activeRequest = useRef(null)

  useEffect(() => {
    let active = true
    document.title = 'Upload a video · GoStream'
    currentUser().then(
      (user) => active && setProfile(user),
      () => active && setSessionError(true),
    )
    return () => {
      active = false
      activeRequest.current?.abort()
    }
  }, [])

  useEffect(() => {
    if (!busy) return
    const warn = (event) => {
      event.preventDefault()
      event.returnValue = ''
    }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [busy])

  async function submit(event) {
    event.preventDefault()
    if (activeRequest.current) return
    setError('')
    const formElement = event.currentTarget
    const form = new FormData(formElement)
    for (const key of ['title', 'description', 'category']) {
      form.set(key, form.get(key).trim())
    }
    if (!form.get('title') || !form.get('category')) {
      setError('Title and category cannot be blank.')
      return
    }
    if (!video?.size || !thumbnail?.size || video.size > 512 * MiB || thumbnail.size > 5 * MiB) {
      setError('Choose a non-empty video up to 512 MiB and thumbnail up to 5 MiB.')
      return
    }
    form.set('video', video)
    form.set('thumbnail', thumbnail)
    const controller = new AbortController()
    activeRequest.current = controller
    setBusy(true)
    setProgress(0)
    try {
      const saved = await uploadVideo(form, {
        signal: controller.signal,
        onProgress: setProgress,
      })
      setResult(saved)
      formElement.reset()
      setVideo(null)
      setThumbnail(null)
    } catch (failure) {
      if (controller.signal.aborted) return
      setError(
        errors[failure.response?.status] ||
          'No upload confirmation was received. The video may already have been saved; retrying may create a duplicate.',
      )
    } finally {
      activeRequest.current = null
      if (!controller.signal.aborted) setBusy(false)
    }
  }

  return (
    <div className="upload-page">
      <header className="site-header">
        <div className="header-inner">
          <Brand />
          {busy ? (
            <span className="upload-muted">Upload in progress</span>
          ) : (
            <Link className="auth-link" to="/">
              Back to account
            </Link>
          )}
        </div>
      </header>
      <main className="upload-main">
        <div className="upload-heading">
          <h1>Upload a video</h1>
          <p className="upload-muted">Add your video, give it a title, and choose a thumbnail.</p>
        </div>
        {sessionError ? (
          <div className="upload-panel" role="alert">
            <h2>Account service unavailable</h2>
            <p>Please reload this page to try again.</p>
          </div>
        ) : profile === undefined ? (
          <p role="status">Checking your session…</p>
        ) : !profile ? (
          <div className="upload-panel">
            <h2>Sign in to upload</h2>
            <p className="upload-muted">Use your GoStream account to add a video.</p>
            <a className="account-action" href="/api/auth/login">
              Sign in
            </a>
          </div>
        ) : result ? (
          <section className="upload-panel upload-success" role="status">
            <span className="upload-badge">UPLOADED</span>
            <h2>Your video has been saved.</h2>
            <p>{result.title}</p>
            <p className="upload-muted">
              Your original video and thumbnail are stored. Playback is not available yet.
            </p>
            <dl>
              <dt>Video ID</dt>
              <dd>{result.id}</dd>
            </dl>
            <button className="account-action" onClick={() => setResult(null)}>
              Upload another video
            </button>
            <Link className="auth-link" to="/">
              Back to account
            </Link>
          </section>
        ) : (
          <form
            onSubmit={submit}
            className="upload-grid"
            aria-label="Upload a video"
            aria-busy={busy}
          >
            <fieldset disabled={busy} className="upload-fields">
              <legend className="sr-only">Video upload</legend>
              <section className="upload-panel">
                <h2>
                  01 <span>Choose your files</span>
                </h2>
                <label className="upload-file" htmlFor="video">
                  <span className="upload-file-title">Video file</span>
                  <span className="upload-muted">MP4 or WebM · Up to 512 MiB</span>
                  <input
                    id="video"
                    name="video"
                    type="file"
                    accept="video/mp4,video/webm,.mp4,.webm"
                    required
                    onChange={(e) => setVideo(e.target.files[0] || null)}
                  />
                  {video && <span className="upload-file-size">{fileSize(video)}</span>}
                </label>
                <label className="upload-file" htmlFor="thumbnail">
                  <span className="upload-file-title">Thumbnail</span>
                  <span className="upload-muted">JPG, PNG or WebP · Up to 5 MiB</span>
                  <input
                    id="thumbnail"
                    name="thumbnail"
                    type="file"
                    accept="image/jpeg,image/png,image/webp,.jpg,.jpeg,.png,.webp"
                    required
                    onChange={(e) => setThumbnail(e.target.files[0] || null)}
                  />
                  {thumbnail && <span className="upload-file-size">{fileSize(thumbnail)}</span>}
                </label>
              </section>
              <section className="upload-panel upload-details">
                <h2>
                  02 <span>Add the details</span>
                </h2>
                <label htmlFor="title">
                  Title <span>Required</span>
                </label>
                <input
                  id="title"
                  name="title"
                  maxLength={200}
                  required
                  placeholder="Give your video a title"
                />
                <label htmlFor="description">
                  Description <span>Optional</span>
                </label>
                <textarea
                  id="description"
                  name="description"
                  rows={5}
                  maxLength={5000}
                  placeholder="What is your video about?"
                />
                <label htmlFor="category">
                  Category <span>Required</span>
                </label>
                <input
                  id="category"
                  name="category"
                  maxLength={100}
                  required
                  placeholder="e.g. Education"
                />
                <p className="upload-hint">Choose a category name that describes your video.</p>
              </section>
            </fieldset>
            <aside className="upload-panel upload-summary">
              <p className="upload-muted">
                Uploading as <strong>{profile.displayName}</strong>
              </p>
              <p className="upload-muted">Keep this page open until your upload is confirmed.</p>
              {error && (
                <p className="upload-error" role="alert">
                  {error}
                </p>
              )}
              {error && (
                <a className="auth-link" href="/api/auth/login">
                  Sign in again
                </a>
              )}
              {busy && (
                <div role="status" className="upload-progress">
                  <label htmlFor="upload-progress">
                    {progress === 100 ? 'Saving your video…' : `Sending files… ${progress}%`}
                  </label>
                  <progress id="upload-progress" max={100} value={progress} />
                </div>
              )}
              <button type="submit" disabled={busy} className="account-action">
                {busy ? 'Uploading…' : 'Upload video'}
              </button>
              <p className="upload-hint">Your video will be stored with your account.</p>
            </aside>
          </form>
        )}
      </main>
      <footer className="site-footer">© {new Date().getFullYear()} GoStream</footer>
    </div>
  )
}
