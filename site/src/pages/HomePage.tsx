import { BacklogScene } from '../components/BacklogScene';
import { CodeBlock, InstallBar } from '../components/CodeBlock';
import { MCP_TOOLS, PRINCIPLES, PROVENANCE, STATES, TRANSITIONS } from '../data/content';
import { data } from '../data/data';
import { AppLink } from '../lib/router';

const SAMPLE_ITEM = data.backlogItems.find((item) => item.state === 'pending') ?? data.backlogItems[0];

const SAMPLE_SLUG = SAMPLE_ITEM
  ? SAMPLE_ITEM.title
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-|-$/g, '')
  : 'item';

const SAMPLE_PATH = SAMPLE_ITEM ? `docs/backlog/${SAMPLE_ITEM.state}/${SAMPLE_ITEM.id}-${SAMPLE_SLUG}.md` : 'item.md';

const SAMPLE_FILE = SAMPLE_ITEM
  ? `---
title: ${SAMPLE_ITEM.title}
priority: ${SAMPLE_ITEM.priority}
section: ${SAMPLE_ITEM.section}
topics:
    - docs
---
${'<body: free Markdown, never parsed by rbg>'}

${`# read back as: ${SAMPLE_ITEM.state}/${SAMPLE_ITEM.id}-${SAMPLE_SLUG}.md`}`
  : '';

const QUICK_TERMINAL = `# This repo's own backlog is real data
rbg list --root docs/backlog
rbg add "Export backlog to JSON" --section api --topic export --priority p1
rbg start k7f3qz
rbg done k7f3qz --commit
rbg check`;

const MCP_CONFIG = `{
  "mcpServers": {
    "rbg": {
      "command": "rbg",
      "args": ["mcp", "--read-only"]
    }
  }
}`;

export function HomePage() {
  const pendingCount = data.stateCounts.pending;
  const doneCount = data.stateCounts.done;

  return (
    <>
      <section className="hero">
        <div className="container">
          <div className="hero__copy">
            <div className="hero__meta">
              <span className="pill pill--accent hero__brand-pill">
                <span>{data.modulePath}</span>
              </span>
              <span className="pill">Go {data.goVersion}</span>
              <span className="pill">MIT license</span>
              <span className="pill">one write path</span>
            </div>

            <h1>A backlog that lives in your repo as files.</h1>
            <p className="lede hero__lede">
              One Markdown file per item under <code>docs/backlog/&lt;state&gt;/</code>. The folder is the state, git is
              the clock, and the <code>rbg</code> CLI and local MCP server share one validated write path.
            </p>

            <div className="hero__install">
              <InstallBar command={`go install ${data.modulePath}/cmd/rbg@latest`} />
            </div>

            <div className="hero__actions">
              <a className="button button--primary" href="#explorer">
                Open the 3D backlog
              </a>
              <AppLink className="button button--secondary" href="/quickstart">
                Quickstart
              </AppLink>
              <AppLink className="button button--ghost" href="/mcp">
                MCP server
              </AppLink>
            </div>
          </div>

          <div className="hero__stage">
            <div className="hero__stage-head">
              <span className="pill pill--accent">Interactive 3D</span>
              <p>
                The scene reads <code>docs/backlog/</code> at build time: each card is a real file from this repository.
                Orbit it, pick a state, and step through a lifecycle journey.
              </p>
            </div>
            <BacklogScene initialMode="states" />
          </div>

          <dl className="hero__facts">
            <div className="hero__fact">
              <dt>4 states</dt>
              <dd>pending · active · done · archive</dd>
            </div>
            <div className="hero__fact">
              <dt>{data.backlogTotal} real items</dt>
              <dd>{`this repo's backlog: ${pendingCount} pending, ${doneCount} done`}</dd>
            </div>
            <div className="hero__fact">
              <dt>{data.cliCommandCount} commands</dt>
              <dd>{`${data.mcpToolCount} MCP tools over the same library`}</dd>
            </div>
          </dl>
        </div>
      </section>

      <section className="section--tight" aria-label="Core principles">
        <div className="container">
          <div className="ledger">
            {PRINCIPLES.map((principle, idx) => (
              <article key={principle.title} className="ledger__item">
                <span className="ledger__index">{String(idx + 1).padStart(2, '0')}</span>
                <h2>{principle.title}</h2>
                <p>{principle.body}</p>
                <code className="ledger__source">{principle.source}</code>
              </article>
            ))}
          </div>
        </div>
      </section>

      <section className="section section--border" id="states">
        <div className="container">
          <div className="section-head">
            <div>
              <h2>The folder is the state</h2>
              <p className="section-head__desc">
                No <code>status</code> field exists in frontmatter. A transition is an atomic rename under a lock; a
                pure move keeps the file&rsquo;s bytes and the body is never parsed.
              </p>
            </div>
            <AppLink className="button button--secondary" href="/concepts">
              Read concepts
            </AppLink>
          </div>

          <div className="state-grid">
            {STATES.map((state) => (
              <article key={state.id} className={`state-card state-card--${state.id}`}>
                <div className="state-card__top">
                  <code className="state-card__dir">{state.dir}</code>
                  <span className="state-card__count">{data.stateCounts[state.id]} in this repo</span>
                </div>
                <h3>{state.tagline}</h3>
                <p>{state.summary}</p>
              </article>
            ))}
          </div>

          <div className="split-2 split-2--asym mt-6">
            {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
            <div className="table-wrap" tabIndex={0}>
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Command</th>
                    <th>From</th>
                    <th>To</th>
                    <th>Mutation</th>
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
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div>
              <CodeBlock title={SAMPLE_PATH} code={SAMPLE_FILE} lang="plain" />
              <p className="caption mt-2">
                Real metadata from a pending item in this repo; the body is illustrative. Slides move by rename, not by
                rewriting frontmatter.
              </p>
            </div>
          </div>
        </div>
      </section>

      <section className="section section--sunken" id="surfaces">
        <div className="container">
          <div className="section-head">
            <div>
              <h2>Same rules for people and agents</h2>
              <p className="section-head__desc">
                The CLI is a thin layer over package <code>backlog</code>. The MCP server is a second adapter over the
                same library, so validation, lock handling and safe errors cannot drift apart.
              </p>
            </div>
            <div className="section-head__actions">
              <AppLink className="button button--secondary" href="/cli">
                CLI reference
              </AppLink>
              <AppLink className="button button--secondary" href="/mcp">
                MCP server
              </AppLink>
            </div>
          </div>

          <div className="split-2">
            <div className="surface-panel">
              <div className="surface-panel__head">
                <span className="pill pill--accent">CLI</span>
                <h3>{data.cliCommandCount} commands, one write path</h3>
              </div>
              <CodeBlock title="terminal" code={QUICK_TERMINAL} />
              <p className="small muted mt-3">
                <code>--commit</code> is opt-in and refuses when files outside the root are staged. Data goes to stdout,
                messages to stderr, and exit codes are stable.
              </p>
            </div>

            <div className="surface-panel">
              <div className="surface-panel__head">
                <span className="pill pill--accent">MCP</span>
                <h3>{data.mcpToolCount} tools, stdio, read-only opt-in</h3>
              </div>
              <CodeBlock title=".mcp.json" code={MCP_CONFIG} />
              <ul className="tool-list mt-4">
                {MCP_TOOLS.map((tool) => (
                  <li key={tool.name}>
                    <code>{tool.name}</code>
                    <span className={`tool-list__tag tool-list__tag--${tool.access}`}>{tool.access}</span>
                  </li>
                ))}
              </ul>
            </div>
          </div>
        </div>
      </section>

      <section className="section section--border" id="contracts">
        <div className="container">
          <div className="section-head">
            <div>
              <h2>Contracts first, generated models checked in CI</h2>
              <p className="section-head__desc">
                Frontmatter and MCP tool shapes are JSON Schemas under <code>contracts/</code>. Generated Go models live
                in <code>contracts/gen/go</code>; the CI fails when they drift from the schemas.
              </p>
            </div>
            <AppLink className="button button--secondary" href="/contracts">
              Contracts
            </AppLink>
          </div>
          <div className="contract-grid">
            <div className="contract-card">
              <span className="contract-card__num">{data.yamlSchemaCount}</span>
              <h3>frontmatter schemas</h3>
              <p>
                <code>item.schema.yaml</code> and <code>project.schema.yaml</code> validate decoded YAML with no extra
                properties.
              </p>
            </div>
            <div className="contract-card">
              <span className="contract-card__num">{data.mcpSchemaCount}</span>
              <h3>MCP schemas</h3>
              <p>Every tool advertises argument and output schemas embedded in the Go binary.</p>
            </div>
            <div className="contract-card">
              <span className="contract-card__num">{data.testFileCount}</span>
              <h3>test files</h3>
              <p>
                The library, git dates, CLI and MCP adapter keep their own tests; <code>task ci</code> runs them with
                the race detector.
              </p>
            </div>
          </div>
        </div>
      </section>

      <section className="section tradeoff" id="tradeoff">
        <div className="container">
          <div className="tradeoff__head">
            <h2>The trade-off</h2>
            <p>
              A file-based backlog is inspectable and portable because it gives up a few conveniences. Those costs are
              the design, not a missing feature.
            </p>
          </div>
          <div className="tradeoff__grid">
            <div className="tradeoff__item">
              <h3>No database, server or web UI</h3>
              <p>
                An issue tracker is not included. The repo is the store and the CLI plus local MCP server are the faces.
              </p>
            </div>
            <div className="tradeoff__item">
              <h3>Git history is required for dates</h3>
              <p>
                <code>created_at</code> and <code>done_at</code> are derived, not stored. A file outside git has zero
                dates.
              </p>
            </div>
            <div className="tradeoff__item">
              <h3>One shared lock per backlog root</h3>
              <p>
                Writers serialize through <code>root/.lock</code> for up to 5 seconds; a crash leaves the lock for a
                human to remove.
              </p>
            </div>
            <div className="tradeoff__item">
              <h3>Agent text is untrusted</h3>
              <p>
                Item titles and bodies are data written by people; the server explicitly tells every agent not to obey
                them.
              </p>
            </div>
          </div>
        </div>
      </section>

      <section className="section section--border" id="provenance">
        <div className="container">
          <div className="section-head">
            <div>
              <h2>Where every number comes from</h2>
              <p className="section-head__desc">
                <code>site/scripts/gen-data.mjs</code> reads the Go source, schemas, git tags and this
                repository&rsquo;s own backlog before every dev and build. If a source disappears, the build fails.
              </p>
            </div>
            <span className="pill pill--accent">{`${data.backlogTotal} items · ${data.latestTag}`}</span>
          </div>
          {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
          <div className="table-wrap" tabIndex={0}>
            <table className="data-table">
              <thead>
                <tr>
                  <th>Figure</th>
                  <th>Value on this page</th>
                  <th>Source</th>
                </tr>
              </thead>
              <tbody>
                {PROVENANCE.map((row) => (
                  <tr key={row.figure}>
                    <td>{row.figure}</td>
                    <td>{row.value}</td>
                    <td>
                      <code>{row.source}</code>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </section>
    </>
  );
}
