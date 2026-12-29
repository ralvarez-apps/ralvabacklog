import { CodeBlock } from '../components/CodeBlock';
import { STATES, TRANSITIONS } from '../data/content';
import { data } from '../data/data';
import { AppLink } from '../lib/router';

const FRONTMATTER_SAMPLE = `---
title: Export backlog to JSON
priority: p1
section: api
topics:
    - export
    - cli
blocked_by:
    - k7f3qz
related:
    - other-project#m4x9pa
---
Free Markdown body. rbg never parses it and keeps it verbatim.

# docs/backlog/pending/<id>-export-backlog-to-json.md`;

const TREE_SAMPLE = `docs/backlog/
├── project.md          # slug, name, sections
├── .lock               # created exclusively by writers, removed on release
├── pending/            # new items
│   └── m4hqbn-rbg-mcp-audit-follow-ups.md
├── active/             # started items
├── done/               # finished items
│   └── a3tkng-finish-publishing-the-repository.md
└── archive/            # parked or dropped items`;

const ID_NOTE = `// backlog/ids.go
const idAlphabet = "0123456789abcdefghjkmnpqrstvwxyz"
const idLength = 6
// i, l, o and u are excluded; 256 % 32 == 0, so one byte maps unbiasedly.`;

const WRITE_NOTE = `// Pure transition: the file's bytes stay untouched
func moveEntry(root string, e entry, to State) (entry, error) {
  dir := filepath.Join(root, dirOf(to))
  if err := os.MkdirAll(dir, permDir); err != nil { ... }
  newPath := filepath.Join(dir, filepath.Base(e.path))
  if err := os.Rename(e.path, newPath); err != nil { ... }
  ...
}`;

export function ConceptsPage() {
  return (
    <div className="container doc-page doc-layout">
      <aside className="doc-toc" aria-label="On this page">
        <div className="doc-toc__title">On this page</div>
        <ul className="doc-toc__list">
          <li>
            <a className="doc-toc__link" href="#folder-is-state">
              The folder is the state
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#item-file">
              The item file
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#ids">
              Random base32 ids
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#git-dates">
              Git-derived dates
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#write-path">
              One write path
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#blockers">
              Blockers and references
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#contracts">
              Contracts and checks
            </a>
          </li>
        </ul>
      </aside>

      <article className="doc-main">
        <div className="doc-header">
          <h1 className="doc-header__title">Concepts</h1>
          <p className="doc-header__desc">
            The model behind <code>{data.modulePath}</code>: four state folders, plain Markdown files, git as the only
            clock, and one library that every surface calls.
          </p>
        </div>

        <section className="doc-section" id="folder-is-state">
          <h2 className="doc-section__title">The folder is the state</h2>
          <p className="doc-section__body">
            An item lives at <code>docs/backlog/&lt;state&gt;/&lt;id&gt;-&lt;slug&gt;.md</code>. The four state folders
            are fixed in <code>backlog/store.go</code>: <code>pending</code>, <code>active</code>, <code>done</code> and{' '}
            <code>archive</code>. No <code>status</code>, <code>created_at</code> or <code>done_at</code> field is
            allowed in frontmatter.
          </p>
          <div className="tree-card mt-4">
            <CodeBlock title="docs/backlog/" code={TREE_SAMPLE} lang="plain" />
          </div>
          <p className="doc-section__body mt-4">
            Because state is a path, a transition is a file move. <code>backlog.Check</code> rejects unknown entries in
            the root and file names that do not match{' '}
            <code>^([0-9a-hjkmnp-tv-z]{'{6}'})-([a-z0-9]+(?:-[a-z0-9]+)*)\\.md$</code>.
          </p>
          {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
          <div className="table-wrap mt-4" tabIndex={0}>
            <table className="data-table">
              <thead>
                <tr>
                  <th>State</th>
                  <th>Folder</th>
                  <th>What it means</th>
                </tr>
              </thead>
              <tbody>
                {STATES.map((state) => (
                  <tr key={state.id}>
                    <td>
                      <code>{state.label}</code>
                    </td>
                    <td>
                      <code>{state.dir}</code>
                    </td>
                    <td>{state.summary}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="doc-section__body mt-4">
            Orbit the four docks and step through the lifecycle journeys in{' '}
            <AppLink href="/#explorer">the 3D explorer</AppLink>.
          </p>
        </section>

        <section className="doc-section" id="item-file">
          <h2 className="doc-section__title">The item file</h2>
          <p className="doc-section__body">
            Frontmatter is small and strict (draft 2020-12 JSON Schema, <code>additionalProperties: false</code>):
            required <code>title</code>, <code>priority</code> (p0–p3) and <code>section</code>; optional{' '}
            <code>topics</code>, <code>blocked_by</code>, <code>related</code> and <code>resolution</code>. The section
            must be declared in <code>project.md</code>. Everything after the closing frontmatter fence is a free
            Markdown body, preserved byte for byte by every operation.
          </p>
          <CodeBlock title="sample item · schema shape" code={FRONTMATTER_SAMPLE} lang="plain" />
          <p className="doc-section__body mt-3">
            <code>resolution</code> is only legal in <code>archive/</code> and only takes <code>dropped</code>.{' '}
            <code>reopen</code> clears it before moving the item back to <code>pending/</code>.
          </p>
        </section>

        <section className="doc-section" id="ids">
          <h2 className="doc-section__title">Random base32 ids</h2>
          <p className="doc-section__body">
            Every item gets six lowercase Crockford base32 characters from <code>crypto/rand</code>. The alphabet omits{' '}
            <code>i</code>, <code>l</code>, <code>o</code> and <code>u</code>; each random byte maps to one symbol with
            no modulo bias because 256 is a multiple of 32. <code>rbg add</code> retries up to{' '}
            <code>maxIDAttempts</code> (10) times if an id is taken, and <code>rbg check</code> reports duplicates
            across folders.
          </p>
          <CodeBlock title="backlog/ids.go" code={ID_NOTE} lang="go" />
        </section>

        <section className="doc-section" id="git-dates">
          <h2 className="doc-section__title">Git-derived dates</h2>
          <p className="doc-section__body">
            <code>gitdates</code> uses <code>go-git</code> directly (no git binary) to derive two dates per file:{' '}
            <code>created_at</code> is the first commit that added the file, following renames like{' '}
            <code>git log --follow</code>; <code>done_at</code> is the latest commit that added or renamed the file to
            its current path.
          </p>
          <ul className="prose-list mt-3">
            <li>
              <strong>Listings walk once.</strong> <code>ForTree</code> computes dates for every file under the root in
              one first-parent history pass instead of one walk per item.
            </li>
            <li>
              <strong>MCP keeps a cache.</strong> <code>backlog.Reader</code> holds a <code>gitdates.Cache</code> keyed
              by repo root, work-tree prefix and HEAD hash. A new commit moves HEAD, so the next call walks again.
            </li>
            <li>
              <strong>Outside git, dates are zero.</strong> A checkout without commits or a file not committed yet
              yields zero values without an error.
            </li>
          </ul>
          <p className="doc-section__body mt-3">
            The <AppLink href="/#explorer">Git dates view of the 3D explorer</AppLink> shows the walk, the rename follow
            and the cache end to end.
          </p>
        </section>

        <section className="doc-section" id="write-path">
          <h2 className="doc-section__title">One write path</h2>
          <p className="doc-section__body">
            Package <code>backlog</code> is the only component that knows the format of <code>docs/backlog/</code>. The
            CLI calls it; the MCP handlers call it; neither edits files itself. Every write runs under a root-level{' '}
            <code>.lock</code> created with <code>O_CREATE|O_EXCL</code> and polled until a 5-second timeout, and then
            re-reads and validates the whole backlog before mutating anything.
          </p>
          <CodeBlock title="backlog/write.go (excerpt)" code={WRITE_NOTE} lang="go" />
          <div className="callout mt-4">
            <strong className="callout__title">Locking and crash safety</strong>
            <p className="callout__body">
              Readers never take the lock. A process that crashes while holding it leaves <code>root/.lock</code> for a
              human to remove once no write is running; writers time out with <code>ErrLockTimeout</code> (CLI exit 6,
              MCP &ldquo;the backlog is busy&rdquo;).
            </p>
          </div>
          {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
          <div className="table-wrap mt-4" tabIndex={0}>
            <table className="data-table">
              <thead>
                <tr>
                  <th>Command</th>
                  <th>From</th>
                  <th>To</th>
                  <th>Mutation</th>
                  <th>Source</th>
                </tr>
              </thead>
              <tbody>
                {TRANSITIONS.map((row) => (
                  <tr key={row.command}>
                    <td>
                      <code>{row.command}</code>
                    </td>
                    <td>{row.from}</td>
                    <td>{row.to}</td>
                    <td>{row.mutation}</td>
                    <td>
                      <code>{row.source}</code>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section className="doc-section" id="blockers">
          <h2 className="doc-section__title">Blockers and references</h2>
          <p className="doc-section__body">
            <code>blocked_by</code> takes local ids (<code>k7f3qz</code>) or qualified project refs (
            <code>project#k7f3qz</code>). Local blockers are evaluated against the file name state index: a blocker is
            open until the blocking item is in <code>done/</code> or <code>archive/</code>, and an unknown local id
            counts as open. Cross-project references are not fetched by this library; <code>rbg check</code> validates
            the reference shape and local targets.
          </p>
          <p className="doc-section__body">
            <code>related</code> only accepts qualified <code>project#id</code> references.
          </p>
        </section>

        <section className="doc-section" id="contracts">
          <h2 className="doc-section__title">Contracts and checks</h2>
          <p className="doc-section__body">
            Frontmatter is specified once in YAML and encoded as JSON Schema; MCP argument and output schemas live as
            JSON files and are embedded in the Go binary. Generated models are committed and verified by{' '}
            <code>task contracts:check</code> and <code>task mcp:check</code>, which regenerate and run{' '}
            <code>git diff --exit-code</code>.
          </p>
          <p className="doc-section__body">
            <code>rbg check</code> validates the whole tree and joins every problem it finds; the MCP <code>check</code>{' '}
            tool fails with the first kind found. Read the <AppLink href="/contracts">Contracts page</AppLink> for the
            schema map.
          </p>
        </section>
      </article>
    </div>
  );
}
