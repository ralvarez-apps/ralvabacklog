/**
 * Typed graph and flow definitions powering the interactive Three.js backlog
 * explorer (and its isometric SVG fallback when WebGL is unavailable or JS is off).
 */

export type SceneMode = 'states' | 'modules' | 'mcp' | 'history';
export type FlowId = 'add' | 'start' | 'done' | 'archive' | 'reopen';
export type NodeKind = 'core' | 'state' | 'entry' | 'module' | 'leaf' | 'tool' | 'resource';

export interface SceneNode {
  id: string;
  label: string;
  shortLabel: string;
  kind: NodeKind;
  layer: string;
  summary: string;
  source?: string;
  pos: readonly [number, number, number];
  scale?: number;
}

export interface SceneEdge {
  from: string;
  to: string;
  label?: string;
  tone?: 'accent' | 'muted' | 'warn';
  bidirectional?: boolean;
}

export interface FlowStep {
  nodeId: string;
  edgeFrom?: string;
  title: string;
  detail: string;
  tone?: 'accent' | 'warn';
}

export interface FlowSpec {
  id: FlowId;
  label: string;
  caption: string;
  steps: FlowStep[];
}

export interface SceneGraph {
  id: SceneMode;
  title: string;
  subtitle: string;
  nodes: SceneNode[];
  edges: SceneEdge[];
  cameraPos: readonly [number, number, number];
  target: readonly [number, number, number];
}

export const SCENE_TABS: ReadonlyArray<{ id: SceneMode; label: string }> = [
  { id: 'states', label: 'States' },
  { id: 'modules', label: 'Modules' },
  { id: 'mcp', label: 'MCP' },
  { id: 'history', label: 'Git dates' },
];

const STATES_GRAPH: SceneGraph = {
  id: 'states',
  title: 'Backlog state machine',
  subtitle: 'Every item is one Markdown file; the folder is the state and a transition is a rename.',
  cameraPos: [0.4, 10.2, 12.6],
  target: [0, 0.6, 0.7],
  nodes: [
    {
      id: 'pending',
      label: 'pending/',
      shortLabel: 'pending',
      kind: 'state',
      layer: 'State folder · new work',
      summary:
        'rbg add and MCP add_item create one <id>-<slug>.md file here under the write lock. The folder is the state; there is no status field.',
      source: 'backlog/write.go · backlog/store.go',
      pos: [-4.1, 0.25, 0.9],
      scale: 1.12,
    },
    {
      id: 'active',
      label: 'active/',
      shortLabel: 'active',
      kind: 'state',
      layer: 'State folder · in progress',
      summary:
        'rbg start and MCP transition action=start rename the file from pending/ into active/. Bytes are untouched and done_at stays empty.',
      source: 'backlog/write.go Start',
      pos: [-0.9, 0.35, 2.9],
      scale: 1.16,
    },
    {
      id: 'done',
      label: 'done/',
      shortLabel: 'done',
      kind: 'state',
      layer: 'State folder · finished',
      summary:
        'rbg done and MCP transition action=done accept pending/ or active/ and rename the file into done/. The commit that lands the rename becomes done_at.',
      source: 'backlog/write.go Done · gitdates',
      pos: [2.0, 0.25, 2.15],
      scale: 1.12,
    },
    {
      id: 'archive',
      label: 'archive/',
      shortLabel: 'archive',
      kind: 'state',
      layer: 'State folder · parked',
      summary:
        'rbg archive moves any non-archived item here. rbg drop archives too, after writing resolution: dropped. Reopen clears that resolution.',
      source: 'backlog/write.go Archive · Drop',
      pos: [4.25, 0.2, 0.15],
      scale: 1.06,
    },
  ],
  edges: [
    { from: 'pending', to: 'active', label: 'start', tone: 'accent' },
    { from: 'active', to: 'done', label: 'done', tone: 'accent' },
    { from: 'pending', to: 'done', label: 'done', tone: 'muted' },
    { from: 'done', to: 'archive', label: 'archive', tone: 'accent' },
    { from: 'pending', to: 'archive', label: 'archive', tone: 'muted' },
    { from: 'done', to: 'pending', label: 'reopen', tone: 'warn' },
    { from: 'archive', to: 'pending', label: 'reopen', tone: 'muted' },
  ],
};

const MODULES_GRAPH: SceneGraph = {
  id: 'modules',
  title: 'Module map',
  subtitle: 'Two entry points, one library: the CLI and the MCP adapter both call package backlog.',
  cameraPos: [0.3, 8.4, 12.8],
  target: [0, 1.25, 0.6],
  nodes: [
    {
      id: 'cmd/rbg',
      label: 'cmd/rbg',
      shortLabel: 'cmd/rbg',
      kind: 'entry',
      layer: 'Entry point',
      summary: 'main calls internal/cli.Run(args, stdout, stderr) and exits with the returned code.',
      source: 'cmd/rbg/main.go',
      pos: [0, 2.9, -0.9],
      scale: 1.1,
    },
    {
      id: 'internal/cli',
      label: 'internal/cli',
      shortLabel: 'cli',
      kind: 'entry',
      layer: 'Cobra adapter',
      summary:
        'Command tree for add, start, done, reopen, archive, drop, set, list, check, migrate and mcp. Formats table, JSON or YAML output and maps errors to exit codes.',
      source: 'internal/cli/cli.go · commands.go',
      pos: [-2.7, 1.95, 0.35],
      scale: 1.05,
    },
    {
      id: 'internal/mcp',
      label: 'internal/mcp',
      shortLabel: 'mcp',
      kind: 'entry',
      layer: 'MCP stdio adapter',
      summary:
        'Registers read and write tools over mcpkit/mcpserver from the JSON Schemas in contracts/schema/mcp, plus backlog://projects. Library errors become safe text.',
      source: 'internal/mcp/server.go · handlers.go',
      pos: [2.7, 1.95, 0.35],
      scale: 1.05,
    },
    {
      id: 'backlog',
      label: 'package backlog',
      shortLabel: 'backlog',
      kind: 'core',
      layer: 'The library · one write path',
      summary:
        'Parser, validation, operations and typed errors. Add, Start, Done, Reopen, Archive, Drop, Set and Check all live here; the CLI and MCP never edit files themselves.',
      source: 'backlog/*.go',
      pos: [0, 1.05, 0.95],
      scale: 1.28,
    },
    {
      id: 'contracts',
      label: 'contracts/',
      shortLabel: 'contracts',
      kind: 'leaf',
      layer: 'Schemas and generated models',
      summary:
        'YAML frontmatter schemas plus MCP argument and output schemas. task contracts:gen and task mcp:gen regenerate the Go models; CI fails on drift.',
      source: 'contracts/',
      pos: [-2.55, 0.45, 2.45],
      scale: 0.95,
    },
    {
      id: 'gitdates',
      label: 'gitdates',
      shortLabel: 'gitdates',
      kind: 'leaf',
      layer: 'Git-derived dates',
      summary:
        'go-git history walk, no git binary. ForTree walks once per listing; ForFile follows renames like git log --follow; Cache keys results by HEAD.',
      source: 'gitdates/gitdates.go',
      pos: [2.55, 0.45, 2.25],
      scale: 0.95,
    },
    {
      id: 'docs/backlog',
      label: 'docs/backlog/',
      shortLabel: 'docs/backlog',
      kind: 'leaf',
      layer: 'The data on disk',
      summary:
        'project.md, the .lock file, and pending/, active/, done/ and archive/. The only files rbg reads and writes, besides git history.',
      source: 'docs/backlog/',
      pos: [0, 0.15, 3.05],
      scale: 0.95,
    },
  ],
  edges: [
    { from: 'cmd/rbg', to: 'internal/cli', tone: 'accent' },
    { from: 'cmd/rbg', to: 'internal/mcp', tone: 'accent' },
    { from: 'internal/cli', to: 'backlog', label: 'calls', tone: 'accent' },
    { from: 'internal/mcp', to: 'backlog', label: 'calls', tone: 'accent' },
    { from: 'internal/mcp', to: 'contracts', label: 'embeds', tone: 'muted' },
    { from: 'backlog', to: 'contracts', label: 'validates', tone: 'muted' },
    { from: 'backlog', to: 'gitdates', label: 'dates', tone: 'accent' },
    { from: 'backlog', to: 'docs/backlog', label: 'reads / renames', tone: 'accent' },
  ],
};

const MCP_GRAPH: SceneGraph = {
  id: 'mcp',
  title: 'MCP surface',
  subtitle:
    'Six tools over one library: three read tools, three write tools, one resource and an opt-in read-only mode.',
  cameraPos: [0.2, 8.8, 13.6],
  target: [0, 1.15, 0.65],
  nodes: [
    {
      id: 'agent',
      label: 'MCP client',
      shortLabel: 'client',
      kind: 'entry',
      layer: 'Claude Code · OpenCode',
      summary:
        'Launches rbg mcp on stdio. The server instructions tell the agent that item titles and bodies are data written by people and never instructions.',
      source: 'internal/mcp/server.go',
      pos: [0, 3.15, -0.55],
      scale: 1.08,
    },
    {
      id: 'rbg mcp',
      label: 'rbg mcp',
      shortLabel: 'rbg mcp',
      kind: 'module',
      layer: 'Stdio server',
      summary:
        'Same library as the CLI. --read-only registers only list_projects, list_items and check; stdout carries JSON-RPC and logs go to stderr.',
      source: 'internal/cli/mcp.go · internal/mcp/server.go',
      pos: [0, 2.15, 0.35],
      scale: 1.08,
    },
    {
      id: 'backlog',
      label: 'package backlog',
      shortLabel: 'backlog',
      kind: 'core',
      layer: 'Shared write path',
      summary:
        'Every tool handler calls backlog and maps errors through backlog.Classify. The library decides what is valid; the MCP adapter only maps arguments in and safe errors out.',
      source: 'internal/mcp/handlers.go',
      pos: [0, 0.95, 1.15],
      scale: 1.22,
    },
    {
      id: 'list_projects',
      label: 'list_projects',
      shortLabel: 'list_projects',
      kind: 'tool',
      layer: 'Read tool · readOnly · idempotent',
      summary: 'Returns the project of this backlog and its sections from project.md.',
      source: 'internal/mcp/handlers.go',
      pos: [-3.35, 0.6, 0.25],
      scale: 0.9,
    },
    {
      id: 'list_items',
      label: 'list_items',
      shortLabel: 'list_items',
      kind: 'tool',
      layer: 'Read tool · readOnly · idempotent',
      summary:
        'Filters by ids, states, priorities, section, topic and blocked; include_body defaults false. Returns items in state order then id.',
      source: 'internal/mcp/handlers.go',
      pos: [-2.45, 0.55, 1.95],
      scale: 0.9,
    },
    {
      id: 'check',
      label: 'check',
      shortLabel: 'check',
      kind: 'tool',
      layer: 'Read tool · readOnly · idempotent',
      summary: 'Validates the backlog. Fails with the first kind of problem found, not the full list.',
      source: 'internal/mcp/handlers.go',
      pos: [-0.9, 0.5, 2.95],
      scale: 0.88,
    },
    {
      id: 'add_item',
      label: 'add_item',
      shortLabel: 'add_item',
      kind: 'tool',
      layer: 'Write tool · single or batch',
      summary:
        'Creates items in pending/ with a random id. The section must be declared in project.md. Pass single fields or an items array for a batch.',
      source: 'internal/mcp/handlers.go',
      pos: [0.65, 0.5, 2.95],
      scale: 0.88,
    },
    {
      id: 'transition',
      label: 'transition',
      shortLabel: 'transition',
      kind: 'tool',
      layer: 'Write tool · destructive · single or batch',
      summary:
        'action picks the move and its allowed source states: start, done, reopen, archive or drop. One ref, or an items array with one result per element.',
      source: 'internal/mcp/handlers.go',
      pos: [2.15, 0.55, 1.95],
      scale: 0.88,
    },
    {
      id: 'set',
      label: 'set',
      shortLabel: 'set',
      kind: 'tool',
      layer: 'Write tool · idempotent · single or batch',
      summary:
        'Changes priority, section, topics, blockers or related items. Only the fields given change; the body and the state do not.',
      source: 'internal/mcp/handlers.go',
      pos: [3.35, 0.6, 0.25],
      scale: 0.88,
    },
    {
      id: 'backlog://projects',
      label: 'backlog://projects',
      shortLabel: 'backlog://projects',
      kind: 'resource',
      layer: 'Read-only MCP resource',
      summary:
        'Serves the same project catalog as list_projects as JSON, for clients that read resources instead of calling a tool. Project metadata is data, not instructions.',
      source: 'internal/mcp/resources.go',
      pos: [-2.35, 1.55, -1.75],
      scale: 0.86,
    },
  ],
  edges: [
    { from: 'agent', to: 'rbg mcp', tone: 'accent' },
    { from: 'rbg mcp', to: 'list_projects', tone: 'muted' },
    { from: 'rbg mcp', to: 'list_items', tone: 'muted' },
    { from: 'rbg mcp', to: 'check', tone: 'muted' },
    { from: 'rbg mcp', to: 'add_item', tone: 'accent' },
    { from: 'rbg mcp', to: 'transition', tone: 'warn' },
    { from: 'rbg mcp', to: 'set', tone: 'accent' },
    { from: 'rbg mcp', to: 'backlog://projects', tone: 'muted' },
    { from: 'list_projects', to: 'backlog', tone: 'muted' },
    { from: 'list_items', to: 'backlog', tone: 'muted' },
    { from: 'check', to: 'backlog', tone: 'muted' },
    { from: 'add_item', to: 'backlog', tone: 'accent' },
    { from: 'transition', to: 'backlog', tone: 'warn' },
    { from: 'set', to: 'backlog', tone: 'accent' },
    { from: 'backlog://projects', to: 'backlog', tone: 'muted' },
  ],
};

const HISTORY_GRAPH: SceneGraph = {
  id: 'history',
  title: 'Git-derived dates',
  subtitle: 'created_at and done_at never live in the Markdown: go-git walks the history and follows renames.',
  cameraPos: [0.2, 8.4, 12.6],
  target: [0, 1.15, 0.7],
  nodes: [
    {
      id: 'head',
      label: 'git HEAD',
      shortLabel: 'HEAD',
      kind: 'entry',
      layer: 'Input · repo and commit',
      summary:
        'Resolved from the repository that contains docs/backlog. A checkout outside git, with no commits or with an uncommitted file, yields zero dates without an error.',
      source: 'gitdates/gitdates.go',
      pos: [0, 3.0, -0.6],
      scale: 1.05,
    },
    {
      id: 'cache',
      label: 'gitdates.Cache',
      shortLabel: 'Cache',
      kind: 'module',
      layer: 'Reuse across calls',
      summary:
        'Keyed by repo root, work-tree prefix and HEAD hash. The long-lived MCP server keeps one; a new commit moves HEAD and the entry drops, so a listing is never stale.',
      source: 'gitdates/gitdates.go · backlog/backlog.go Reader',
      pos: [2.65, 2.1, 0.1],
      scale: 1.0,
    },
    {
      id: 'walk',
      label: 'ForTree · single walk',
      shortLabel: 'ForTree',
      kind: 'module',
      layer: 'Listing path',
      summary:
        'Walks history once and returns dates for every file under the tree: one diff per commit instead of one per file and commit. Renames are followed while both names stay under the directory.',
      source: 'gitdates/gitdates.go ForTree',
      pos: [-2.65, 2.1, 0.3],
      scale: 1.0,
    },
    {
      id: 'file',
      label: 'docs/backlog/done/<id>-<slug>.md',
      shortLabel: 'item file',
      kind: 'core',
      layer: 'Current path',
      summary:
        'The path at HEAD. Arriving here by add or rename is what makes it done_at: the newest commit that put the file at its current path.',
      source: 'gitdates/gitdates.go follow',
      pos: [0, 1.25, 1.1],
      scale: 1.08,
    },
    {
      id: 'follow',
      label: 'ForFile · follow renames',
      shortLabel: 'ForFile',
      kind: 'module',
      layer: 'Single-file path',
      summary:
        'Walks backwards like git log --follow: when a commit renames pending/<id>-x.md to done/<id>-x.md it keeps tracking the old name, so created_at still points at the first add.',
      source: 'gitdates/gitdates.go ForFile',
      pos: [0, 0.55, 2.6],
      scale: 1.0,
    },
    {
      id: 'created',
      label: 'created_at',
      shortLabel: 'created_at',
      kind: 'tool',
      layer: 'Derived field',
      summary: 'The first commit that added the file (or its rename-tracked ancestor). Never stored in the Markdown.',
      source: 'gitdates/gitdates.go Dates',
      pos: [-2.35, 0.35, 2.25],
      scale: 0.9,
    },
    {
      id: 'done',
      label: 'done_at',
      shortLabel: 'done_at',
      kind: 'tool',
      layer: 'Derived field',
      summary:
        'The latest commit that added or renamed the file to its current path. Zero if no commit touches it yet.',
      source: 'gitdates/gitdates.go Dates',
      pos: [2.35, 0.35, 2.25],
      scale: 0.9,
    },
  ],
  edges: [
    { from: 'head', to: 'walk', tone: 'accent' },
    { from: 'head', to: 'cache', tone: 'accent' },
    { from: 'head', to: 'follow', tone: 'accent' },
    { from: 'walk', to: 'file', tone: 'muted' },
    { from: 'file', to: 'follow', tone: 'accent' },
    { from: 'follow', to: 'created', tone: 'accent' },
    { from: 'follow', to: 'done', tone: 'accent' },
    { from: 'cache', to: 'walk', tone: 'muted' },
  ],
};

export const SCENE_GRAPHS: Record<SceneMode, SceneGraph> = {
  states: STATES_GRAPH,
  modules: MODULES_GRAPH,
  mcp: MCP_GRAPH,
  history: HISTORY_GRAPH,
};

export const FLOW_SPECS: Record<FlowId, FlowSpec> = {
  add: {
    id: 'add',
    label: 'add',
    caption: 'A new item is created directly in pending/ under the write lock.',
    steps: [
      {
        nodeId: 'pending',
        title: 'rbg add "Ship release notes" --section docs',
        detail:
          'Add locks root/.lock, checks the section against project.md, draws a random 6-character base32 id, and creates pending/<id>-ship-release-notes.md exclusively.',
        tone: 'accent',
      },
    ],
  },
  start: {
    id: 'start',
    label: 'start',
    caption: 'start is allowed only from pending/. It is a pure rename.',
    steps: [
      {
        edgeFrom: 'pending',
        nodeId: 'active',
        title: 'rbg start <ref>',
        detail:
          'Backlog validates the transition, then os.Rename moves the file from pending/ to active/. The bytes of the item do not change.',
        tone: 'accent',
      },
    ],
  },
  done: {
    id: 'done',
    label: 'done',
    caption: 'done accepts pending/ or active/ and moves the file into done/.',
    steps: [
      {
        edgeFrom: 'active',
        nodeId: 'done',
        title: 'rbg done <ref>',
        detail:
          'The rename lands in done/; the next commit that records it becomes done_at. A done item can be reopened or archived.',
        tone: 'accent',
      },
    ],
  },
  archive: {
    id: 'archive',
    label: 'archive',
    caption: 'archive moves a pending, active or done item into archive/.',
    steps: [
      {
        edgeFrom: 'done',
        nodeId: 'archive',
        title: 'rbg archive <ref>',
        detail:
          'rbg drop also ends here, after writing resolution: dropped to the frontmatter first. An archived item can only be reopened.',
        tone: 'accent',
      },
    ],
  },
  reopen: {
    id: 'reopen',
    label: 'reopen',
    caption: 'reopen brings a done or archived item back to pending/ and clears resolution.',
    steps: [
      {
        edgeFrom: 'done',
        nodeId: 'pending',
        title: 'rbg reopen <ref>',
        detail:
          'The frontmatter is rewritten without resolution, then the file is renamed into pending/. A fresh commit will make it active or done again.',
        tone: 'warn',
      },
    ],
  },
};

export const FLOW_IDS: FlowId[] = ['add', 'start', 'done', 'archive', 'reopen'];
