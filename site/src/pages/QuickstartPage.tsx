import { CodeBlock, InstallBar } from '../components/CodeBlock';
import { data } from '../data/data';

const INSTALL = `# Install the rbg binary into $(go env GOBIN)
go install ${data.modulePath}/cmd/rbg@latest

# Or from a checkout
task build:rbg      # writes bin/rbg
bin/rbg --version`;

const PROJECT_FILE = `---
slug: ralvabacklog
name: ralvabacklog
sections:
    - ralvabacklog
    - tech-debt
    - docs
---
Optional free-text project description.

# docs/backlog/project.md`;

const FIRST_ITEM = `# The root defaults to docs/backlog; --root or RBG_ROOT overrides it
rbg add "Export backlog to JSON" --section api --topic export --priority p1

# Inspect what it wrote
rbg list --state pending
rbg start k7f3qz
rbg done k7f3qz --commit
rbg check`;

const MCP_INSTALL = `# Register the server in .mcp.json and opencode.json (idempotent)
rbg mcp install
rbg mcp install --read-only --for opencode --name backlog

# Or run it by hand on stdio
rbg mcp --root docs/backlog --read-only`;

const MIGRATE = `# Convert a list-style backlog on a copy first
rbg migrate docs/backlog/bus.md --dry-run
rbg migrate docs/backlog/bus.md --project bus --root /tmp/copy/docs/backlog`;

export function QuickstartPage() {
  return (
    <div className="container doc-page doc-layout">
      <aside className="doc-toc" aria-label="Steps">
        <div className="doc-toc__title">Steps</div>
        <ul className="doc-toc__list">
          <li>
            <a className="doc-toc__link" href="#step-1">
              1. Install rbg
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#step-2">
              2. Declare the project
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#step-3">
              3. Add and move items
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#step-4">
              4. Register the MCP server
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#step-5">
              5. Migrate a list backlog
            </a>
          </li>
        </ul>
      </aside>

      <article className="doc-main">
        <div className="doc-header">
          <h1 className="doc-header__title">Quickstart</h1>
          <p className="doc-header__desc">
            From zero to a git-backed backlog in five steps. Requires Go {data.goVersion} for building from source and a
            git repository for dates. Executable examples assume the default root, <code>docs/backlog</code>.
          </p>
        </div>

        <div className="callout callout--accent">
          <strong className="callout__title">Already a git repository?</strong>
          <p className="callout__body">
            <code>rbg</code> works on any folder that has <code>docs/backlog/project.md</code>. Dates are derived from
            the containing git repo; outside git or before the first commit, dates are simply zero.
          </p>
        </div>

        <div className="steps mt-6">
          <section className="step-card" id="step-1">
            <div className="step-card__head">
              <span className="step-card__num">1</span>
              <h2>Install rbg</h2>
            </div>
            <p className="doc-section__body">
              Install the binary with <code>go install</code> or build it from a checkout. <code>rbg --version</code>{' '}
              prints the module version and short VCS revision.
            </p>
            <InstallBar command={`go install ${data.modulePath}/cmd/rbg@latest`} />
            <CodeBlock title="terminal" code={INSTALL} />
          </section>

          <section className="step-card" id="step-2">
            <div className="step-card__head">
              <span className="step-card__num">2</span>
              <h2>Declare the project and its sections</h2>
            </div>
            <p className="doc-section__body">
              <code>docs/backlog/project.md</code> names the project and lists the sections items may reference. The
              frontmatter is validated by <code>contracts/yaml/project.schema.yaml</code>; the body is an optional
              free-text description.
            </p>
            <CodeBlock title="docs/backlog/project.md" code={PROJECT_FILE} lang="plain" />
          </section>

          <section className="step-card" id="step-3">
            <div className="step-card__head">
              <span className="step-card__num">3</span>
              <h2>Add and move items</h2>
            </div>
            <p className="doc-section__body">
              <code>add</code> creates one file in <code>pending/</code> with a random 6-character id. Lifecycle
              commands rename it between folders under <code>root/.lock</code>. Pass <code>--commit</code> to commit the
              backlog root after a change (it refuses when files outside the root are staged).
            </p>
            <CodeBlock title="terminal" code={FIRST_ITEM} />
            <p className="small muted">
              Filter with <code>rbg list --state pending,active --section api --blocked</code> and choose output with{' '}
              <code>-o table|json|yaml</code>. Data goes to stdout, messages to stderr.
            </p>
          </section>

          <section className="step-card" id="step-4">
            <div className="step-card__head">
              <span className="step-card__num">4</span>
              <h2>Register the local MCP server</h2>
            </div>
            <p className="doc-section__body">
              <code>rbg mcp install</code> writes the server into <code>.mcp.json</code> for Claude Code and{' '}
              <code>opencode.json</code> for OpenCode, preserving other servers and keys. It is idempotent. Start with{' '}
              <code>--read-only</code> until you trust the agent with writes, and restart the client session after
              installing.
            </p>
            <CodeBlock title="terminal" code={MCP_INSTALL} />
          </section>

          <section className="step-card" id="step-5">
            <div className="step-card__head">
              <span className="step-card__num">5</span>
              <h2>Migrate a list-style backlog</h2>
            </div>
            <p className="doc-section__body">
              <code>rbg migrate</code> reads a Markdown backlog written as sections and checkboxes. Headings map to
              states, <code>P0</code>–<code>P3</code> to priority, and <code>#tags</code> to topics. It refuses a target
              root that already has <code>project.md</code> or items and never deletes the source file. Preview with{' '}
              <code>--dry-run</code> first.
            </p>
            <CodeBlock title="terminal" code={MIGRATE} />
          </section>
        </div>
      </article>
    </div>
  );
}
