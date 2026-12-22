import { Link } from 'react-router-dom'

export default function Brand() {
  return (
    <Link className="brand" to="/" aria-label="GoStream — home">
      <svg viewBox="0 0 40 36" aria-hidden="true">
        <rect x="1" y="2" width="38" height="32" rx="10" fill="var(--accent)" />
        <path d="M15 10Q15 8 17 9L30 17Q31.5 18 30 19L17 27Q15 28 15 26Z" fill="white" />
      </svg>
      GoStream
    </Link>
  )
}
