---
title: Revalidate frontend shell
change: revalidate-frontend-shell
created: 2026-11-16
updated: 2026-11-16
status: implemented
tags:
  - feature
  - openspec
---

# Revalidate frontend shell

## What It Does

The production web host revalidates `index.html` on each visit and keeps a long cache only for fingerprinted scripts and styles. A browser that loads the current shell can open `/privacy-policy` instead of falling through to the dashboard from an older cached app.

## Behavior

- `/`, `/index.html`, and extensionless routes such as `/privacy-policy` return the HTML shell with `Cache-Control: no-cache`.
- An existing hashed `.js` or `.css` file (a hyphen plus at least eight alphanumeric characters before the extension) is served with `Cache-Control: public, max-age=31536000, immutable`.
- A missing hashed `.js` or `.css` file is 404, and the body is not the HTML shell.
- `/favicon.png` and `/api/` are not given that immutable cache. `/api/` is still proxied and is not the shell.
- Browsers that already stored the previous shell keep it until they reload once. This deploy does not purge those copies. After that reload, later deploys revalidate the shell.

Spec: `openspec/specs/frontend-shell-cache/spec.md`

## Where It Lives

- Config: `coffeeshop-frontend/nginx.conf`
- Check: `scripts/check_frontend_shell_cache.py`
- CI: `.github/workflows/frontend-ci.yml` (`build`), `.github/workflows/ci-cd-staging.yml` (`frontend-test`)

## Verification

- `python3 scripts/check_frontend_shell_cache.py` (passed). The first run failed on the old config: shell responses had no `Cache-Control: no-cache`, and a missing hashed script was returned as the HTML shell.

## OpenSpec

- Change (archived): `openspec/changes/archive/2026-12-02-revalidate-frontend-shell/`
- Main spec: `openspec/specs/frontend-shell-cache/spec.md`
