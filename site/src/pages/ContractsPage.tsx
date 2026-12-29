import { CodeBlock } from '../components/CodeBlock';
import { CONTRACTS } from '../data/content';
import { data } from '../data/data';

const ITEM_SCHEMA = `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://ralvarez.dev/ralvabacklog/contracts/item.schema.json
title: Item
description: Frontmatter of a backlog item. The folder defines the state; dates come from git.
type: object
additionalProperties: false
required: [title, priority, section]
properties:
  title:        { type: string, minLength: 1 }
  priority:     { type: string, enum: [p0, p1, p2, p3] }
  section:      { type: string, minLength: 1 }
  topics:       { type: array, uniqueItems: true, items: { type: string, minLength: 1 } }
  blocked_by:   { type: array, uniqueItems: true, items: { $ref: '#/$defs/ref' } }
  related:      { type: array, uniqueItems: true, items: { $ref: '#/$defs/project_ref' } }
  resolution:   { type: string, enum: [dropped] }
$defs:
  id:          { type: string, pattern: '^[0-9a-hjkmnp-tv-z]{6}$' }
  project_ref: { type: string, pattern: '^[a-z0-9]+(-[a-z0-9]+)*#[0-9a-hjkmnp-tv-z]{6}$' }`;

const GENERATE = `# Regenerate and diff the generated Go models
task mcp:gen        # contracts/gen/go/mcp/types.gen.go
task contracts:gen  # contracts/gen/go/backlog/models.gen.go

# CI runs both and fails on drift
task mcp:check
task contracts:check`;

const CI = `task ci
# fmt:check · paths:check · vet · lint · lint:fmt · build · test
# docs:lint · backlog:check · mcp:check · contracts:check`;

export function ContractsPage() {
  return (
    <div className="container doc-page">
      <div className="doc-header">
        <h1 className="doc-header__title">Contracts</h1>
        <p className="doc-header__desc">
          A schema change comes with its fixtures and a changelog line. {data.yamlSchemaCount} frontmatter schemas and{' '}
          {data.mcpSchemaCount} MCP schemas are the source of truth; generated Go models are committed and checked in
          CI.
        </p>
      </div>

      <div className="callout callout--accent">
        <strong className="callout__title">Contract first</strong>
        <p className="callout__body">
          The library decodes into the generated models. The MCP server registers tools directly from the JSON Schemas
          in <code>contracts/schema/mcp</code>, which are embedded with <code>go:embed</code>.
        </p>
      </div>

      <section className="doc-section mt-6">
        <h2 className="doc-section__title">Contract files</h2>
        {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table wrapper must be keyboard-reachable */}
        <div className="table-wrap mt-3" tabIndex={0}>
          <table className="data-table">
            <thead>
              <tr>
                <th>File</th>
                <th>Role</th>
                <th>Source</th>
              </tr>
            </thead>
            <tbody>
              {CONTRACTS.map((row) => (
                <tr key={row.file}>
                  <td>
                    <code>{row.file}</code>
                  </td>
                  <td>{row.role}</td>
                  <td>
                    <code>{row.source}</code>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="doc-section">
        <h2 className="doc-section__title">Item schema (condensed)</h2>
        <p className="doc-section__body">
          The real file is <code>contracts/yaml/item.schema.yaml</code>. It validates the decoded frontmatter, not the
          file: the body is free. The folder check and cross-field rules are enforced by the library and{' '}
          <code>rbg check</code>.
        </p>
        <CodeBlock title="contracts/yaml/item.schema.yaml (condensed)" code={ITEM_SCHEMA} lang="plain" />
      </section>

      <section className="doc-section">
        <h2 className="doc-section__title">Generated models and CI gates</h2>
        <p className="doc-section__body">
          The generators are pinned as Go tools, so the models are reproducible. Each check task regenerates into the
          working tree and fails when <code>git diff --exit-code</code> sees a change.
        </p>
        <CodeBlock title="terminal" code={GENERATE} />
        <p className="doc-section__body mt-4">
          <code>task ci</code> runs the same job as the <code>ci.yml</code> workflow:
        </p>
        <CodeBlock title="terminal" code={CI} />
      </section>

      <section className="doc-section">
        <h2 className="doc-section__title">Fixtures</h2>
        <p className="doc-section__body">
          Shared fixtures live under <code>contracts/yaml/examples/</code>, with <code>item/</code> and{' '}
          <code>project/</code> subfolders used by the Go contract tests in <code>backlog/contracts_test.go</code>.
          Change a schema and its fixtures together.
        </p>
      </section>
    </div>
  );
}
