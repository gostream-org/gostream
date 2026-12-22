const paths = {
  menu: 'M3 5h18M3 12h18M3 19h18',
  search: 'm16 16 5 5',
  upload: 'M12 16V3m-6 6 6-6 6 6M3 15v4q0 2 2 2h14q2 0 2-2v-4',
  notifications: 'M5 10a7 7 0 0 1 14 0c0 3 1 5 2 7H3c1-2 2-4 2-7M10 21h4',

  video: 'M5 4h14q3 0 3 3v10q0 3-3 3H5q-3 0-3-3V7q0-3 3-3ZM10 9l5 3-5 3Z',
  home: 'M3 3h7v10H3zM14 3h7v6h-7zM3 17h7v4H3zM14 13h7v8h-7z',
  trending: 'M2 13h5l3-9 4 16 3-10 2 3h3',
  subscriptions: 'M9 9a4 4 0 1 0 0-8 4 4 0 1 0 0 8ZM2 20v-1a7 7 0 0 1 14 0v1M19 6v6m-3-3h6',
  history: 'M6 4v16M11 5h10M11 12h7M11 19h5M3 12l3 3 3-3',
  later: 'M6 3h12a1 1 0 0 1 1 1v17l-7-5-7 5V4a1 1 0 0 1 1-1ZM9 8h6',
  liked: 'M12 21 4 13C-2 6 7 0 12 6c5-6 14 0 8 7Z',
  playlists: 'M12 3 2 8l10 5 10-5ZM2 12l10 5 10-5M2 16l10 5 10-5',
  arrow: 'm9 6 6 6-6 6',
  Shorts: 'M14 2 4 14h7l-1 8 10-13h-7Z',
  sort: 'M3 6h18M3 12h12M3 18h6',
  sun: 'M12 7a5 5 0 1 1 0 10 5 5 0 1 1 0-10M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1 1m12 12 1 1M5 19l1-1M18 6l1-1',
  user: 'M12 3a4 4 0 1 1 0 8 4 4 0 1 1 0-8M4 21q0-7 8-7t8 7Z',
}
export default function Icon({ name }) {
  return (
    <svg
      className={name === 'Shorts' ? 'short-logo' : undefined}
      viewBox="0 0 24 24"
      aria-hidden="true"
    >
      {name === 'search' && <circle cx="10.5" cy="10.5" r="7.5" />}
      <path d={paths[name]} />
    </svg>
  )
}
