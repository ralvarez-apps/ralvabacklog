import { CodeBlock } from '../components/CodeBlock';
import { CLI_ROWS, EXIT_CODES } from '../data/content';
import { data } from '../data/data';

const EXAMPLES = `rbg add "Export backlog to JSON" --section api --topic export --priority p1
rbg list --state pending,active --section api
rbg list --blocked
rbg set k7f3qz --priority p0 --topic export,cli
rbg start k7f3qz --commit
rbg check`;

const GLOBAL_FLAGS = `--root <dir>         backlog root (default docs/backlog, env RBG_ROOT)
-o, --output <fmt>   table | json | yaml (default table)
--commit             commit the backlog root after a change
--version            module version and short VCS revision`;

export function CliPage() {
  return (
    <div className="container doc-page">
      <div className="doc-header">
        <h1 className="doc-header__title">CLI reference</h1>
        <p className="doc-header__desc">
          <code>rbg</code> is a thin Cobra layer over package <code>backlog</code>: {data.cliCommandCount} commands
          registered in <code>internal/cli/cli.go</code> plus the <code>mcp install</code> subcommand. Every command
          applies the same library rules as the MCP server.
        </p>
      </div>

      <div className="callout callout--accent">
        <strong className="callout__title">The root is always docs/backlog/</strong>
        <p className="callout__body">
          Set it with <code>--root &lt;dir&gt;</code> or <code>RBG_ROOT</code>. Reads never take the write lock; writes
          acquire <code>root/.lock</code> and re-read the tree before mutating it.
        </p>
      </div>

      <section className="doc-section mt-6">
        <h2 className="doc-section__title">Global flags</h2>
        <CodeBlock title="rbg --help" code={GLOBAL_FLAGS} lang="plain" />
        <p className="doc-section__body mt-3">
          <code>--commit</code> commits the whole backlog root with a message such as{' '}
          <code>backlog: start k7f3qz Export backlog to JSON</code>. It needs a git repo and configured{' '}
          <code>user.name</code> / <code>user.email</code>, and refuses when files outside the root are already staged.
        </p>
      </section>

      <section className="doc-section">
        <h2 className="doc-section__title">Commands</h2>
        {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
        <div className="table-wrap mt-3" tabIndex={0}>
          <table className="data-table">
            <thead>
              <tr>
                <th>Command</th>
                <th>Purpose</th>
                <th>Flags and behavior</th>
                <th>Source</th>
              </tr>
            </thead>
            <tbody>
              {CLI_ROWS.map((row) => (
                <tr key={row.command}>
                  <td>
                    <code>{row.command}</code>
                  </td>
                  <td>{row.purpose}</td>
                  <td>{row.details}</td>
                  <td>
                    <code>{row.source}</code>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="doc-section__body mt-3">
          <code>&lt;ref&gt;</code> is an id such as <code>k7f3qz</code> or <code>&lt;project&gt;#&lt;id&gt;</code> for a
          cross-project reference. Invalid flags or arguments exit with code 2; invalid data exits with code 3.
        </p>
      </section>

      <section className="doc-section">
        <h2 className="doc-section__title">Examples</h2>
        <CodeBlock title="terminal" code={EXAMPLES} />
      </section>

      <section className="doc-section">
        <h2 className="doc-section__title">Exit codes</h2>
        <p className="doc-section__body">
          Scripts can branch on these. The shared values come from <code>term/cli</code> so the table lives in one
          place; the message goes to stderr.
        </p>
        {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
        <div className="table-wrap mt-3" tabIndex={0}>
          <table className="data-table">
            <thead>
              <tr>
                <th>Code</th>
                <th>Meaning</th>
              </tr>
            </thead>
            <tbody>
              {EXIT_CODES.map((row) => (
                <tr key={row.code}>
                  <td>
                    <code>{row.code}</code>
                  </td>
                  <td>{row.meaning}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
