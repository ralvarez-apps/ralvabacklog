import { CHANGELOG } from '../data/content';

export function ChangelogPage() {
  return (
    <div className="container doc-page">
      <div className="doc-header">
        <h1 className="doc-header__title">Changelog</h1>
        <p className="doc-header__desc">
          Release history of <code>go.ralva.dev/ralvabacklog</code>. The source of truth is the repository&rsquo;s{' '}
          <code>CHANGELOG.md</code>.
        </p>
      </div>

      <div className="changelog">
        {CHANGELOG.map((entry) => (
          <article key={entry.version} className="changelog__entry">
            <div className="changelog__head">
              <h2>{entry.version}</h2>
              {entry.date && <span className="pill">{entry.date}</span>}
            </div>
            {entry.sections.map((section) => (
              <div key={section.heading} className="changelog__section">
                <h3>{section.heading}</h3>
                <ul className="prose-list">
                  {section.items.map((item) => (
                    <li key={item}>{item}</li>
                  ))}
                </ul>
              </div>
            ))}
          </article>
        ))}
      </div>
    </div>
  );
}
