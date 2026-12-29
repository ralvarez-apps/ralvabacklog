---
title: Deploy the ralvabacklog site and wire the site workflows
priority: p3
section: ralvabacklog
topics:
    - site
    - ci
---
The site in `site/` is built and gated locally but not deployed. Publish it and make the manual workflows runnable in CI.

## Work

- Decide the hostname (placeholder in `site/.env.example` and `site/wrangler.jsonc` is `rbg.ralva.dev`) and set the `SITE_HOST` GitHub Actions variable.
- Set secrets `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID` and `GH_PRIVATE_MODULES_TOKEN` (packages:read for `@ralvarez-ts/*`).
- Run `task site:deploy` (or dispatch `deploy-site.yml`) and verify live routes, CSP headers, `og.png`, sitemap and canonical/OG URLs with `SITE_URL` set.
- Dispatch `check-site.yml` once to confirm the CI path.
- Optional: add the site URL to the `ralvabacklog` entry in `ralvarez.dev` and decide whether to revisit shared site helpers in `@ralvarez-ts/ui-landing`.

## Done when

The site is live at the chosen hostname and both site workflows pass from GitHub Actions.

## Status 2026-12-29

- Live at `https://rbg.ralva.dev` on Cloudflare Worker `ralvabacklog-site`; all 7 routes, strict CSP headers, `og.png`, `sitemap.xml` and canonical/OG URLs verified.
- `check-site.yml` and `deploy-site.yml` both pass from GitHub Actions at `ddc3de5`.
- `SITE_HOST` variable and required GitHub secrets configured; `site/.env` stays git-ignored.
