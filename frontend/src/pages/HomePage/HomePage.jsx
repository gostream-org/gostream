import { useEffect } from 'react'
import { useOutletContext } from 'react-router-dom'
import Icon from '../../shared/components/Icon'
import './HomePage.css'

export default function HomePage() {
  const { query, clear } = useOutletContext()
  useEffect(() => {
    document.title = 'GoStream'
  }, [])
  return (
    <main className="wrap">
      {!query && (
        <section className="shorts-shelf">
          <div className="section-title">
            <h2>
              <Icon name="Shorts" />
              Shorts
            </h2>
            <div className="row">
              <a aria-disabled="true">Watch all</a>
              <button disabled aria-label="Previous Shorts">
                <Icon name="arrow" />
              </button>
              <button disabled aria-label="More Shorts">
                <Icon name="arrow" />
              </button>
            </div>
          </div>
          <p>No Shorts available yet</p>
        </section>
      )}
      <div className="section-title">
        <h1>{query ? `Search results for “${query}”` : 'Explore'}</h1>
        <label className="sorting">
          <Icon name="sort" />
          <select aria-label="Sort videos" disabled>
            <option>Latest</option>
            <option>Popular</option>
          </select>
        </label>
      </div>
      <section className="empty">
        <h2>No videos found</h2>
        {query && (
          <button className="primary" onClick={clear}>
            Clear search
          </button>
        )}
      </section>
    </main>
  )
}
