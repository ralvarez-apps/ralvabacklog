/**
 * Counts real figures straight from the ralvabacklog Go repository and writes
 * src/data/generated.json (git-ignored). Fails loudly if expected sources vanish.
 */
import { execSync } from 'node:child_process';
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const SITE = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const REPO = resolve(SITE, '..');

function read(rel) {
  const file = join(REPO, rel);
  if (!existsSync(file)) throw new Error(`gen-data: missing source file ${rel}`);
  return readFileSync(file, 'utf8');
}

function list(rel) {
  const dir = join(REPO, rel);
  if (!existsSync(dir)) throw new Error(`gen-data: missing source directory ${rel}`);
  return readdirSync(dir);
}

const goMod = read('go.mod');
const modulePath = goMod.match(/^module\s+(\S+)/m)?.[1];
const goVersion = goMod.match(/^go\s+(\S+)/m)?.[1];
if (!modulePath || !goVersion) {
  throw new Error('gen-data: failed to parse module path or go version from go.mod');
}

const latestTag =
  execSync('git tag --sort=-v:refname', { cwd: REPO, encoding: 'utf8' })
    .split('\n')
    .map((line) => line.trim())
    .find((line) => /^v\d+\.\d+\.\d+$/.test(line)) ?? 'v0.0.0';

// CLI commands from internal/cli/cli.go (AddCommand block).
const cliRoot = read('internal/cli/cli.go');
const cliCommands = [...cliRoot.matchAll(/a\.([a-z]+)Cmd\(\)|a\.transitionCmd\("([a-z]+)"/g)].map((m) => m[1] ?? m[2]);
const uniqueCliCommands = [...new Set(cliCommands)];
if (uniqueCliCommands.length < 10) {
  throw new Error(`gen-data: expected at least 10 CLI commands, parsed ${uniqueCliCommands.length}`);
}

// MCP tools, annotations and resource from internal/mcp.
const handlers = read('internal/mcp/handlers.go');
const mcpTools = [...handlers.matchAll(/Name:\s*"([a-z_]+)"/g)].map((m) => m[1]);
if (mcpTools.length !== 6) throw new Error(`gen-data: expected 6 MCP tools, parsed ${mcpTools.length}`);
const readToolCount = mcpTools.filter((n) => ['list_projects', 'list_items', 'check'].includes(n)).length;
const writeToolCount = mcpTools.length - readToolCount;
const resourceSrc = read('internal/mcp/resources.go');
const resourceUri = resourceSrc.match(/const uriProjects = "([^"]+)"/)?.[1];
if (!resourceUri) throw new Error('gen-data: failed to parse MCP resource URI');

// Contract schemas.
const mcpSchemaFiles = list('contracts/schema/mcp').filter((f) => f.endsWith('.json'));
const yamlSchemas = list('contracts/yaml').filter((f) => f.endsWith('.schema.yaml'));
if (mcpSchemaFiles.length < 8) throw new Error('gen-data: MCP schema files missing');
if (yamlSchemas.length !== 2) throw new Error(`gen-data: expected 2 YAML schemas, found ${yamlSchemas.length}`);

// This repository's own backlog: counts and real items per state.
const STATES = ['pending', 'active', 'done', 'archive'];
function parseScalar(src, key) {
  const match = src.match(new RegExp(`^${key}:\\s*(.*)$`, 'm'));
  if (!match) return '';
  return match[1].trim().replace(/^['"]|['"]$/g, '');
}
const backlogItems = [];
const stateCounts = {};
for (const state of STATES) {
  const dir = join(REPO, 'docs/backlog', state);
  let files = [];
  try {
    files = readdirSync(dir).filter((f) => f.endsWith('.md') && /^[0-9a-z]{6}-/.test(f));
  } catch {
    files = [];
  }
  files.sort();
  stateCounts[state] = files.length;
  for (const file of files) {
    const raw = readFileSync(join(dir, file), 'utf8');
    const src = raw.split('---', 3)[1] ?? '';
    const id = file.slice(0, 6);
    const title = parseScalar(src, 'title') || file.slice(7, -3).replaceAll('-', ' ');
    const priority = parseScalar(src, 'priority') || 'p2';
    const section = parseScalar(src, 'section') || 'unsorted';
    const resolution = parseScalar(src, 'resolution');
    backlogItems.push({ id, state, title, priority, section, resolution });
  }
}
const backlogTotal = backlogItems.length;
if (backlogTotal < 20) throw new Error(`gen-data: expected at least 20 backlog items, found ${backlogTotal}`);

const testFileCount = [
  ...list('backlog'),
  ...list('gitdates'),
  ...list('internal/cli'),
  ...list('internal/mcp'),
].filter((f) => f.endsWith('_test.go')).length;

const guideCount = list('docs/guides').filter((f) => f.endsWith('.md')).length;

const data = {
  modulePath,
  goVersion,
  latestTag,
  cliCommandCount: uniqueCliCommands.length,
  cliCommands: uniqueCliCommands,
  mcpToolCount: mcpTools.length,
  mcpReadToolCount: readToolCount,
  mcpWriteToolCount: writeToolCount,
  mcpTools,
  mcpResourceUri: resourceUri,
  mcpSchemaCount: mcpSchemaFiles.length,
  yamlSchemaCount: yamlSchemas.length,
  guideCount,
  testFileCount,
  backlogTotal,
  stateCounts,
  backlogItems,
  generatedFrom: {
    module: modulePath,
    tag: latestTag,
    go: goVersion,
  },
};

const out = join(SITE, 'src/data/generated.json');
writeFileSync(out, `${JSON.stringify(data, null, 2)}\n`);
console.log(
  `gen-data: ${modulePath} ${latestTag} (go ${goVersion}) — ${uniqueCliCommands.length} CLI commands, ${mcpTools.length} MCP tools, ${mcpSchemaFiles.length} MCP schemas, ${yamlSchemas.length} YAML schemas, ${backlogTotal} real backlog items (pending ${stateCounts.pending}, active ${stateCounts.active}, done ${stateCounts.done}, archive ${stateCounts.archive})`,
);
