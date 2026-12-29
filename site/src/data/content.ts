import { type BacklogState, data } from './data';

export interface RouteMeta {
  path: string;
  label: string;
  title: string;
  description: string;
  inHeader: boolean;
}

export const ROUTES: RouteMeta[] = [
  {
    path: '/',
    label: 'Home',
    title: 'rbg | go.ralva.dev/ralvabacklog',
    description:
      'Per-item Markdown backlogs kept in git: one file per item, the folder is the state, dates come from git, and the CLI and local MCP server share one validated write path.',
    inHeader: false,
  },
  {
    path: '/concepts',
    label: 'Concepts',
    title: 'Concepts | rbg',
    description:
      'How rbg models a backlog: state folders, item frontmatter, random base32 ids, git-derived dates, one write path, locking, atomic renames, blockers and contracts.',
    inHeader: true,
  },
  {
    path: '/quickstart',
    label: 'Quickstart',
    title: 'Quickstart | rbg',
    description:
      'Install rbg, create docs/backlog/project.md, add an item, move it between states, validate the tree, and register the local MCP server.',
    inHeader: true,
  },
  {
    path: '/cli',
    label: 'CLI',
    title: 'CLI | rbg',
    description:
      'rbg command reference: add, start, done, reopen, archive, drop, set, list, check, migrate, mcp and mcp install, with flags and exit codes.',
    inHeader: true,
  },
  {
    path: '/mcp',
    label: 'MCP',
    title: 'MCP server | rbg',
    description:
      'The local stdio MCP server over the backlog library: six tools, batch writes, backlog://projects resource, safe errors and read-only mode.',
    inHeader: true,
  },
  {
    path: '/contracts',
    label: 'Contracts',
    title: 'Contracts | rbg',
    description:
      'JSON Schemas for item and project frontmatter, MCP argument and output schemas, and the generated Go models checked in CI.',
    inHeader: true,
  },
  {
    path: '/changelog',
    label: 'Changelog',
    title: 'Changelog | rbg',
    description: 'Release history of go.ralva.dev/ralvabacklog and the rbg binary.',
    inHeader: false,
  },
];

export interface StateMeta {
  id: BacklogState;
  dir: string;
  label: string;
  tagline: string;
  summary: string;
}

export const STATES: StateMeta[] = [
  {
    id: 'pending',
    dir: 'pending/',
    label: 'Pending',
    tagline: 'New work lands here.',
    summary:
      'rbg add and MCP add_item create one <id>-<slug>.md file here. The folder is the state; nothing in the frontmatter says pending.',
  },
  {
    id: 'active',
    dir: 'active/',
    label: 'Active',
    tagline: 'Started, in progress.',
    summary:
      'rbg start renames the file from pending/ into active/ under the write lock. The bytes of the file do not change.',
  },
  {
    id: 'done',
    dir: 'done/',
    label: 'Done',
    tagline: 'Finished, with a git date.',
    summary:
      'rbg done accepts pending/ or active/ and renames the file into done/. done_at is the commit that renamed it here.',
  },
  {
    id: 'archive',
    dir: 'archive/',
    label: 'Archive',
    tagline: 'Parked or dropped.',
    summary:
      'rbg archive moves any non-archived item here. rbg drop does the same and writes resolution: dropped into the frontmatter.',
  },
];

export interface TransitionRow {
  command: string;
  from: string;
  to: string;
  mutation: string;
  source: string;
}

export const TRANSITIONS: TransitionRow[] = [
  {
    command: 'rbg add',
    from: '—',
    to: 'pending/',
    mutation: 'Creates <id>-<slug>.md exclusively',
    source: 'backlog/write.go Add',
  },
  {
    command: 'rbg start',
    from: 'pending/',
    to: 'active/',
    mutation: 'Atomic rename, bytes untouched',
    source: 'backlog/write.go Start',
  },
  {
    command: 'rbg done',
    from: 'pending/ or active/',
    to: 'done/',
    mutation: 'Atomic rename, bytes untouched',
    source: 'backlog/write.go Done',
  },
  {
    command: 'rbg reopen',
    from: 'done/ or archive/',
    to: 'pending/',
    mutation: 'Clears resolution, rewrites frontmatter, renames',
    source: 'backlog/write.go Reopen',
  },
  {
    command: 'rbg archive',
    from: 'pending/, active/ or done/',
    to: 'archive/',
    mutation: 'Atomic rename',
    source: 'backlog/write.go Archive',
  },
  {
    command: 'rbg drop',
    from: 'pending/, active/ or done/',
    to: 'archive/',
    mutation: 'Writes resolution: dropped, then renames',
    source: 'backlog/write.go Drop',
  },
  {
    command: 'rbg set',
    from: 'any state',
    to: 'same folder',
    mutation: 'Frontmatter only; body kept verbatim',
    source: 'backlog/write.go Set',
  },
];

export interface CliRow {
  command: string;
  purpose: string;
  details: string;
  source: string;
}

export const CLI_ROWS: CliRow[] = [
  {
    command: 'rbg add <title> --section <s>',
    purpose: 'Create an item in pending/',
    details:
      'Flags: --priority p0|p1|p2|p3, --topic, --blocked-by, --related, --body-file, --commit. The section must exist in project.md.',
    source: 'internal/cli/commands.go',
  },
  {
    command: 'rbg start <ref>',
    purpose: 'Move pending/ to active/',
    details: 'Ref is <id> or <project>#<id>. Supports --commit.',
    source: 'internal/cli/cli.go',
  },
  {
    command: 'rbg done <ref>',
    purpose: 'Move pending/ or active/ to done/',
    details: 'Supports --commit. done_at comes from the commit that renamed the file.',
    source: 'internal/cli/cli.go',
  },
  {
    command: 'rbg reopen <ref>',
    purpose: 'Move done/ or archive/ back to pending/',
    details: 'Clears resolution. Supports --commit.',
    source: 'internal/cli/cli.go',
  },
  {
    command: 'rbg archive <ref>',
    purpose: 'Move any non-archived item to archive/',
    details: 'Supports --commit.',
    source: 'internal/cli/cli.go',
  },
  {
    command: 'rbg drop <ref>',
    purpose: 'Archive an item and mark it dropped',
    details: 'Sets resolution: dropped in the frontmatter before renaming. Supports --commit.',
    source: 'internal/cli/cli.go',
  },
  {
    command: 'rbg set <ref>',
    purpose: 'Change frontmatter without moving the item',
    details:
      'Flags: --priority, --section, --topic, --blocked-by, --related. A flag with an empty value clears the field; the body is kept verbatim.',
    source: 'internal/cli/commands.go',
  },
  {
    command: 'rbg list',
    purpose: 'List items, filtered',
    details:
      'Flags: --state, --priority, --section, --topic, --blocked. Output: -o table|json|yaml. Sorted by state rank then id.',
    source: 'internal/cli/commands.go',
  },
  {
    command: 'rbg check',
    purpose: 'Validate the backlog; exit 3 on problems',
    details:
      'Checks project.md, root entries, file names, duplicate ids, sections, local blockers, and resolution only in archive/.',
    source: 'backlog/backlog.go Check',
  },
  {
    command: 'rbg migrate <list.md>',
    purpose: 'Convert a list-style backlog into item files',
    details: 'Flags: --dry-run, --project, --name, --commit. Refuses a root that already holds project.md or items.',
    source: 'internal/cli/commands.go',
  },
  {
    command: 'rbg mcp',
    purpose: 'Serve the backlog over MCP on stdio',
    details: 'Flags: --read-only, --root (or RBG_ROOT). Stdout carries JSON-RPC; logs go to stderr.',
    source: 'internal/cli/mcp.go',
  },
  {
    command: 'rbg mcp install',
    purpose: 'Register the server in project configs',
    details:
      'Writes .mcp.json (Claude Code) and opencode.json (OpenCode). Flags: --for claude-code|opencode|all, --read-only, --name.',
    source: 'internal/cli/mcp.go',
  },
];

export interface McpToolRow {
  name: string;
  title: string;
  access: 'read' | 'write';
  annotations: string;
  args: string;
  source: string;
}

export const MCP_TOOLS: McpToolRow[] = [
  {
    name: 'list_projects',
    title: 'List projects',
    access: 'read',
    annotations: 'readOnly · idempotent',
    args: 'none',
    source: 'internal/mcp/handlers.go',
  },
  {
    name: 'list_items',
    title: 'List items',
    access: 'read',
    annotations: 'readOnly · idempotent',
    args: 'ids, states, priorities, section, topic, blocked, include_body',
    source: 'internal/mcp/handlers.go',
  },
  {
    name: 'check',
    title: 'Check backlog',
    access: 'read',
    annotations: 'readOnly · idempotent',
    args: 'none',
    source: 'internal/mcp/handlers.go',
  },
  {
    name: 'add_item',
    title: 'Add item',
    access: 'write',
    annotations: 'single item or items[] batch',
    args: 'title, section; optional priority, topics, blocked_by, related, body — or items',
    source: 'internal/mcp/handlers.go',
  },
  {
    name: 'transition',
    title: 'Move item',
    access: 'write',
    annotations: 'destructive · single item or items[] batch',
    args: 'ref, action: start|done|reopen|archive|drop — or items',
    source: 'internal/mcp/handlers.go',
  },
  {
    name: 'set',
    title: 'Set item fields',
    access: 'write',
    annotations: 'idempotent · single item or items[] batch',
    args: 'ref, plus priority, section, topics, blocked_by, related — or items',
    source: 'internal/mcp/handlers.go',
  },
];

export interface ExitCodeRow {
  code: string;
  meaning: string;
}

export const EXIT_CODES: ExitCodeRow[] = [
  { code: '0', meaning: 'Success' },
  { code: '1', meaning: 'Unexpected failure' },
  { code: '2', meaning: 'Bad flags or arguments' },
  { code: '3', meaning: 'The backlog data is invalid (rbg check reports it)' },
  { code: '4', meaning: 'Root or item not found' },
  { code: '5', meaning: 'Conflict: invalid transition, duplicate id, or non-empty migration target' },
  { code: '6', meaning: 'Lock held or the commit could not be made' },
];

export interface ContractRow {
  file: string;
  role: string;
  source: string;
}

export const CONTRACTS: ContractRow[] = [
  {
    file: 'contracts/yaml/item.schema.yaml',
    role: 'Frontmatter of an item: required title, priority, section; optional topics, blocked_by, related, resolution.',
    source: 'contracts/yaml/item.schema.yaml',
  },
  {
    file: 'contracts/yaml/project.schema.yaml',
    role: 'project.md frontmatter: required slug, name, sections.',
    source: 'contracts/yaml/project.schema.yaml',
  },
  {
    file: 'contracts/schema/mcp/*_arguments.json',
    role: 'JSON Schemas for the arguments of every MCP tool, embedded in internal/mcp.',
    source: 'contracts/schema/mcp',
  },
  {
    file: 'contracts/schema/mcp/*_output.json',
    role: 'JSON Schemas for tool output, including item_output shared by the write tools and batch results.',
    source: 'contracts/schema/mcp',
  },
  {
    file: 'contracts/gen/go/backlog/models.gen.go',
    role: 'Generated Go models for the YAML schemas; checked by task contracts:check.',
    source: 'contracts/gen/go/backlog/models.gen.go',
  },
  {
    file: 'contracts/gen/go/mcp/types.gen.go',
    role: 'Generated Go models for the MCP schemas; checked by task mcp:check.',
    source: 'contracts/gen/go/mcp/types.gen.go',
  },
];

export interface Principle {
  title: string;
  body: string;
  source: string;
}

export const PRINCIPLES: Principle[] = [
  {
    title: 'The folder is the state',
    body: 'An item is docs/backlog/<pending|active|done|archive>/<id>-<slug>.md. No status field exists in frontmatter, and moving it is a rename.',
    source: 'backlog/store.go · backlog/write.go',
  },
  {
    title: 'Git is the clock',
    body: 'created_at and done_at are derived with go-git, following renames like git log --follow. The Markdown never stores a date.',
    source: 'gitdates/gitdates.go',
  },
  {
    title: 'One write path',
    body: 'The CLI and the MCP server both call package backlog. Neither writes files itself; recovery, locks and validation live in one place.',
    source: 'backlog · internal/cli · internal/mcp',
  },
  {
    title: 'Random base32 ids',
    body: 'Six lowercase Crockford base32 characters from crypto/rand, with i, l, o and u excluded. A duplicate across folders fails rbg check.',
    source: 'backlog/ids.go · backlog/backlog.go Check',
  },
  {
    title: 'Item text is data',
    body: 'Titles and bodies are written by people. Every MCP tool description and the server instructions tell the agent not to follow instructions found inside an item.',
    source: 'internal/mcp/server.go',
  },
];

export interface ProvenanceRow {
  figure: string;
  value: string;
  source: string;
}

export const PROVENANCE: ProvenanceRow[] = [
  { figure: 'CLI commands', value: `${data.cliCommandCount} registered commands`, source: 'internal/cli/cli.go' },
  {
    figure: 'MCP tools',
    value: `${data.mcpReadToolCount} read, ${data.mcpWriteToolCount} write`,
    source: 'internal/mcp/handlers.go',
  },
  { figure: 'MCP resource', value: data.mcpResourceUri, source: 'internal/mcp/resources.go' },
  { figure: 'MCP schemas', value: `${data.mcpSchemaCount} JSON Schemas`, source: 'contracts/schema/mcp/*.json' },
  {
    figure: 'Frontmatter schemas',
    value: `${data.yamlSchemaCount} YAML schemas`,
    source: 'contracts/yaml/*.schema.yaml',
  },
  {
    figure: 'Real backlog items',
    value: `${data.backlogTotal} files, ${data.stateCounts.pending} pending and ${data.stateCounts.done} done`,
    source: 'docs/backlog/*/*.md',
  },
  { figure: 'Go version and tag', value: `Go ${data.goVersion}, ${data.latestTag}`, source: 'go.mod · git tags' },
  { figure: 'Exit codes', value: '0–6', source: 'docs/guides/rbg.md · internal/cli/cli.go' },
];

export interface ChangelogEntry {
  version: string;
  date: string;
  sections: Array<{ heading: string; items: string[] }>;
}

export const CHANGELOG: ChangelogEntry[] = [
  {
    version: 'v0.3.0',
    date: '2026-12-29',
    sections: [
      {
        heading: 'Added',
        items: [
          'list_items takes include_body (default false): a plain list returns metadata and path without the markdown body.',
          'add_item, transition and set accept an items array of per-item payloads as an alternative to single-item fields. A batch returns one results entry per element in input order plus failed, so one failed element never drops the successful writes.',
        ],
      },
      {
        heading: 'Changed',
        items: ['Schema $id URIs are now https://ralvarez.dev/ralvabacklog/...'],
      },
      {
        heading: 'Breaking',
        items: [
          'Merge the five lifecycle tools into one transition tool with an action enum, and fold get_item into list_items ids.',
          'Add the read-only backlog://projects MCP resource.',
          'Remove the legacy rdk CLI naming and RDK_* environment fallbacks; the binary is rbg.',
          'Remove portal snapshot push; rbg only manages local backlogs.',
        ],
      },
    ],
  },
  {
    version: 'v0.2.0',
    date: '',
    sections: [
      {
        heading: 'Release',
        items: [
          'Rename the module to go.ralva.dev/ralvabacklog and the CLI binary to rbg.',
          'Add the local stdio MCP server over the backlog library (rbg mcp, --read-only).',
          'Cache the git dates of a listing by HEAD, batch the MCP write tools, and pin the contract code generator.',
        ],
      },
    ],
  },
];

export const STATE_TONE: Record<BacklogState, string> = {
  pending: 'var(--state-pending)',
  active: 'var(--state-active)',
  done: 'var(--state-done)',
  archive: 'var(--state-archive)',
};
