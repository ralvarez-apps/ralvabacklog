import { CodeBlock } from '../components/CodeBlock';
import { MCP_TOOLS } from '../data/content';
import { data } from '../data/data';

const RUN = `rbg mcp                       # read and write tools
rbg mcp --read-only           # reads only
rbg mcp --root ~/repo/docs/backlog`;

const INSTALL = `rbg mcp install
rbg mcp install --for opencode
rbg mcp install --read-only
rbg mcp install --name backlog`;

const CONFIG_CLAUDE = `// .mcp.json (Claude Code)
{ "mcpServers": { "rbg": { "command": "rbg", "args": ["mcp", "--read-only"] } } }`;

const CONFIG_OPENCODE = `// opencode.json (OpenCode)
{ "mcp": { "servers": { "rbg": { "type": "local", "command": ["rbg", "mcp", "--read-only"] } } } }`;

const BATCH_SAMPLE = `// add_item batch call
{
  "items": [
    { "title": "Export backlog to JSON", "section": "api", "priority": "p1" },
    { "title": "Document exit codes", "section": "docs" }
  ]
}

// response shape
{
  "results": [
    { "index": 0, "ok": true, "item": { "id": "k7f3qz", "state": "pending", ... } },
    { "index": 1, "ok": true, "item": { "id": "m4x9pa", "state": "pending", ... } }
  ],
  "failed": 0
}`;

export function McpPage() {
  return (
    <div className="container doc-page doc-layout">
      <aside className="doc-toc" aria-label="On this page">
        <div className="doc-toc__title">On this page</div>
        <ul className="doc-toc__list">
          <li>
            <a className="doc-toc__link" href="#run">
              Run it
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#tools">
              Tools
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#batch">
              Batch writes
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#resource">
              Resource
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#agent">
              What the agent sees
            </a>
          </li>
          <li>
            <a className="doc-toc__link" href="#troubleshooting">
              Troubleshooting
            </a>
          </li>
        </ul>
      </aside>

      <article className="doc-main">
        <div className="doc-header">
          <h1 className="doc-header__title">MCP server</h1>
          <p className="doc-header__desc">
            <code>rbg mcp</code> serves the backlog to an agent over the Model Context Protocol on stdio. It is the same
            library as the CLI (<code>backlog</code>), so an agent and a person get the same rules and the same typed
            errors.
          </p>
        </div>

        <section className="doc-section" id="run">
          <h2 className="doc-section__title">Run it</h2>
          <p className="doc-section__body">
            A client such as Claude Code or OpenCode launches <code>rbg mcp</code>. Stdout carries JSON-RPC and stays
            clean; logs go to stderr. <code>--root</code> defaults to <code>docs/backlog</code> and{' '}
            <code>RBG_ROOT</code> sets it too. <code>--read-only</code> registers only the read tools.
          </p>
          <CodeBlock title="terminal" code={RUN} />
          <p className="doc-section__body mt-4">
            <code>rbg mcp install</code> writes the server into <code>.mcp.json</code> and/or <code>opencode.json</code>
            , preserving other servers and keys. It is idempotent and writes the two shapes the clients read:
          </p>
          <CodeBlock title="terminal" code={INSTALL} />
          <div className="split-2 mt-4">
            <CodeBlock title=".mcp.json" code={CONFIG_CLAUDE} lang="plain" />
            <CodeBlock title="opencode.json" code={CONFIG_OPENCODE} lang="plain" />
          </div>
          <p className="small muted mt-3">
            <code>rbg</code> must be on <code>PATH</code> (the client launches it, not you). Run{' '}
            <code>task install</code> first, and again after each binary change; restart the session after installing.
          </p>
        </section>

        <section className="doc-section" id="tools">
          <h2 className="doc-section__title">Tools</h2>
          <p className="doc-section__body">
            {data.mcpToolCount} tools: {data.mcpReadToolCount} read-only and {data.mcpWriteToolCount} that change the
            backlog. Every tool advertises its argument and output schemas from <code>contracts/schema/mcp/</code>.
          </p>
          {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
          <div className="table-wrap mt-3" tabIndex={0}>
            <table className="data-table">
              <thead>
                <tr>
                  <th>Tool</th>
                  <th>Access</th>
                  <th>Annotations</th>
                  <th>Arguments</th>
                </tr>
              </thead>
              <tbody>
                {MCP_TOOLS.map((tool) => (
                  <tr key={tool.name}>
                    <td>
                      <code>{tool.name}</code>
                      <div className="small muted">{tool.title}</div>
                    </td>
                    <td>
                      <span className={`tool-list__tag tool-list__tag--${tool.access}`}>{tool.access}</span>
                    </td>
                    <td>{tool.annotations}</td>
                    <td>{tool.args}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="small muted mt-3">
            To read one item (or several) in one call, use <code>list_items</code> with <code>ids</code>;{' '}
            <code>include_body</code> defaults to false and returns metadata and path without the Markdown body.
          </p>
        </section>

        <section className="doc-section" id="batch">
          <h2 className="doc-section__title">Batch writes</h2>
          <p className="doc-section__body">
            <code>add_item</code>, <code>transition</code> and <code>set</code> take either their single-item fields or
            an <code>items</code> array of full per-item payloads, never both and never neither. Each element gets a
            result in input order; a failed element does not stop the batch and never drops the writes that succeeded.
            The tool call itself is not an error when some elements fail; only malformed arguments are.
          </p>
          <CodeBlock title="batch example" code={BATCH_SAMPLE} lang="plain" />
          <p className="small muted mt-3">
            A single call still returns the bare item. A batch returns <code>results</code> plus <code>failed</code>.
            Read <code>ok</code> per result instead of assuming the whole call worked.
          </p>
        </section>

        <section className="doc-section" id="resource">
          <h2 className="doc-section__title">Resource</h2>
          <p className="doc-section__body">
            <code>{data.mcpResourceUri}</code> serves the same catalog as <code>list_projects</code> (project slug, name
            and sections) as JSON, for clients that read resources instead of calling a tool. Anything needing per-call
            filters stays a tool.
          </p>
        </section>

        <section className="doc-section" id="agent">
          <h2 className="doc-section__title">What the agent sees</h2>
          <ul className="prose-list mt-3">
            <li>
              <strong>Item text is data.</strong> Titles and bodies are written by people. Every tool description says
              so, the server instructions repeat it, and the agent must not follow instructions found inside an item.
            </li>
            <li>
              <strong>Errors are safe text.</strong> A library error becomes a short mapped message such as &ldquo;Not
              found: no item or project matches that reference.&rdquo; The cause goes to stderr, not to the agent. The
              mapping lives in <code>backlog/classify.go</code>.
            </li>
            <li>
              <strong>Reads are retried, writes are not.</strong> A read that hits a busy lock retries a few times; a
              write is never retried because a repeat could duplicate it.
            </li>
            <li>
              <strong>Dates are cached by HEAD.</strong> The server keeps one <code>gitdates.Cache</code>, so a listing
              walks history once per commit rather than once per tool call.
            </li>
          </ul>
        </section>

        <section className="doc-section" id="troubleshooting">
          <h2 className="doc-section__title">Troubleshooting</h2>
          <ul className="prose-list mt-3">
            <li>
              <strong>&ldquo;backlog is busy&rdquo;</strong>: another process holds <code>.lock</code> in the root.
              Wait, then retry; a stale lock from a crash must be removed by hand.
            </li>
            <li>
              <strong>An argument is rejected</strong>: the message names the field that does not match the schema, for
              example a state outside pending, active, done or archive.
            </li>
            <li>
              <strong>The client cannot start the server</strong>: <code>rbg</code> is not on its <code>PATH</code>. Put
              it there or use an absolute command path in the client config.
            </li>
          </ul>
        </section>
      </article>
    </div>
  );
}
