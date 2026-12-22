import { Link } from 'react-router-dom'

export default function Brand() {
  return (
    <Link className="brand" to="/" aria-label="GoStream — home">
      <svg viewBox="0 0 36 36" aria-hidden="true">
        <rect width="36" height="36" rx="10" fill="var(--accent)" />
        <path
          d="M7 16v4m5-9v14m6-19v24m6-19v14m5-9v4"
          stroke="white"
          strokeWidth="3"
          strokeLinecap="round"
        />
      </svg>
      GoStream
    </Link>
  )
}
