import { NavLink } from 'react-router-dom'
import Icon from './Icon'

function NavigationItem({ name, label = name }) {
  return (
    <button disabled title={label} aria-label={label}>
      <Icon name={name} />
      <span className="label-text">{label}</span>
    </button>
  )
}

export default function Sidebar({ clear, light, onToggleTheme }) {
  return (
    <aside id="rail" aria-label="Main navigation">
      <NavLink to="/" aria-label="Home" title="Home" onClick={clear}>
        <Icon name="home" />
        <span className="label-text">Home</span>
      </NavLink>
      <NavigationItem name="Shorts" />
      <NavigationItem name="trending" label="Trending" />
      <NavigationItem name="subscriptions" label="Subscriptions" />
      <h3>Library</h3>
      <NavigationItem name="history" label="History" />
      <NavigationItem name="later" label="Watch later" />
      <NavigationItem name="liked" label="Liked videos" />
      <NavigationItem name="playlists" label="Playlists" />
      <h3>Subscriptions</h3>
      <small>Follow a channel to see it here.</small>
      <div className="rail-foot">
        <button id="theme" aria-label="Switch theme" title="Switch theme" onClick={onToggleTheme}>
          <Icon name="sun" />
          <span className="label-text">{light ? 'Dark' : 'Light'} mode</span>
        </button>
      </div>
    </aside>
  )
}
