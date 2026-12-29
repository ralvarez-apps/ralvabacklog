/**
 * Playwright + axe-core verification gate across all prerendered routes.
 * Checks zero axe violations (wcag2a/aa/21aa/22aa), zero console/page errors,
 * zero horizontal overflow at 1440 and 390, light/dark themes, JS-off reading,
 * and interactive control smoke tests.
 */
import { createReadStream, existsSync, readFileSync, statSync } from 'node:fs';
import { createServer } from 'node:http';
import { dirname, extname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright-core';

import { chromePath } from './chrome.mjs';

const SITE = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const DIST = join(SITE, 'dist');
const AXE_SRC = readFileSync(join(SITE, 'node_modules/axe-core/axe.min.js'), 'utf8');
const GENERATED = JSON.parse(readFileSync(join(SITE, 'src/data/generated.json'), 'utf8'));

const ROUTES = ['/', '/concepts', '/quickstart', '/cli', '/mcp', '/contracts', '/changelog'];
const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.woff2': 'font/woff2',
  '.json': 'application/json',
  '.txt': 'text/plain; charset=utf-8',
  '.xml': 'application/xml; charset=utf-8',
};

const server = createServer((req, res) => {
  const urlPath = (req.url ?? '/').split('?')[0];
  let filePath = join(DIST, urlPath === '/' ? 'index.html' : urlPath);
  if (!existsSync(filePath) || statSync(filePath).isDirectory()) {
    const nested = join(DIST, urlPath, 'index.html');
    if (existsSync(nested)) filePath = nested;
  }
  if (!existsSync(filePath) || statSync(filePath).isDirectory()) {
    res.writeHead(404);
    res.end('Not found');
    return;
  }
  res.setHeader('Content-Type', MIME[extname(filePath)] ?? 'application/octet-stream');
  createReadStream(filePath).pipe(res);
});

await new Promise((r) => server.listen(0, '127.0.0.1', r));
const { port } = server.address();
const base = `http://127.0.0.1:${port}`;

const failures = [];
const browser = await chromium.launch({ executablePath: chromePath() });

async function runAxe(page, label) {
  await page.addScriptTag({ content: AXE_SRC });
  const result = await page.evaluate(() =>
    window.axe.run(document, {
      runOnly: { type: 'tag', values: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'] },
    }),
  );
  if (result.violations.length) {
    for (const v of result.violations) {
      failures.push(`${label} axe [${v.id}]: ${v.help} (${v.nodes.length} nodes)`);
    }
  }
}

try {
  // 1. All routes smoke + overflow + pageerror check at 1440 dark + axe on key routes
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: 'dark' });
  const page = await ctx.newPage();
  page.on('pageerror', (e) => failures.push(`pageerror: ${e.message}`));
  page.on('console', (m) => {
    if (m.type() === 'error') failures.push(`console.error: ${m.text()}`);
  });

  for (const route of ROUTES) {
    const resp = await page.goto(`${base}${route}`, { waitUntil: 'networkidle' });
    if (resp?.status() !== 200) failures.push(`${route}: HTTP ${resp?.status()}`);
    await page.evaluate(async () => {
      window.scrollTo(0, document.body.scrollHeight);
      await new Promise((r) => setTimeout(r, 80));
      window.scrollTo(0, 0);
    });
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
    if (overflow) failures.push(`${route} 1440px horizontal overflow`);
    await runAxe(page, `${route} 1440 dark`);
  }

  // Interactive smoke tests on the 3D explorer
  await page.goto(`${base}/`, { waitUntil: 'networkidle' });
  await page.getByRole('tab', { name: 'MCP' }).click();
  await page.waitForTimeout(150);
  const mcpPanel = await page.getByRole('tab', { name: 'MCP' }).getAttribute('aria-selected');
  if (mcpPanel !== 'true') failures.push('MCP tab did not activate');
  const mcpChipVisible = await page.getByRole('button', { name: 'add_item' }).isVisible();
  if (!mcpChipVisible) failures.push('MCP mode did not show tool chips');

  await page.getByRole('tab', { name: 'States' }).click();
  await page.waitForTimeout(100);
  await page.getByRole('button', { name: 'done', exact: true }).click();
  await page.waitForTimeout(100);
  const doneHeading = await page.locator('.scene-inspector__title').textContent();
  if (doneHeading !== 'done/') failures.push(`States chip did not select done/: ${doneHeading}`);
  const doneCount = await page.locator('.scene-items__count').textContent();
  const expectedDone = String(GENERATED.stateCounts.done);
  if (doneCount !== expectedDone) {
    failures.push(`done/ item count mismatch: ${doneCount} (expected ${expectedDone})`);
  }

  await page.getByRole('button', { name: 'reopen', exact: true }).click();
  await page.waitForTimeout(100);
  const pendingHeading = await page.locator('.scene-inspector__title').textContent();
  if (pendingHeading !== 'pending/') failures.push(`reopen journey did not select pending/: ${pendingHeading}`);

  // Light theme axe on Home + MCP + Concepts
  await page.addInitScript(() => localStorage.setItem('rbg-theme', 'light'));
  for (const route of ['/', '/mcp', '/concepts']) {
    await page.goto(`${base}${route}`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(150);
    await runAxe(page, `${route} 1440 light`);
  }
  await ctx.close();

  // 2. Mobile 390x844 overflow + axe on Home
  const ctxM = await browser.newContext({ viewport: { width: 390, height: 844 }, colorScheme: 'dark' });
  const pageM = await ctxM.newPage();
  for (const route of ROUTES) {
    await pageM.goto(`${base}${route}`, { waitUntil: 'networkidle' });
    const overflow = await pageM.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
    if (overflow) failures.push(`${route} 390px horizontal overflow`);
  }
  await pageM.goto(`${base}/`, { waitUntil: 'networkidle' });
  await runAxe(pageM, '/ 390 dark');
  await ctxM.close();

  // 3. JS-off prerendered HTML readability check
  const ctxNoJs = await browser.newContext({ javaScriptEnabled: false, viewport: { width: 1440, height: 900 } });
  const pageNoJs = await ctxNoJs.newPage();
  await pageNoJs.goto(`${base}/`, { waitUntil: 'domcontentloaded' });
  const h1 = await pageNoJs.locator('h1').textContent();
  if (!h1?.includes('A backlog that lives in your repo as files.'))
    failures.push(`JS-off missing prerendered h1: ${h1}`);
  await ctxNoJs.close();
} finally {
  await browser.close();
  server.close();
}

if (failures.length) {
  console.error(`verify FAILED (${failures.length} issues):`);
  for (const f of failures) console.error(' -', f);
  process.exit(1);
}
console.log(`verify: ${ROUTES.length} routes clean across axe (dark/light/mobile), overflow, smoke tests, and JS-off.`);
