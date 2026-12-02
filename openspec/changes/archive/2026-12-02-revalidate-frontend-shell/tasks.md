# Tasks

## 1. Shell cache behavior

- [x] 1.1 Write `scripts/check_frontend_shell_cache.py` (stdlib only) that starts `nginx:alpine` with `coffeeshop-frontend/nginx.conf` and a fixture tree, then asserts the scenarios in `specs/frontend-shell-cache/spec.md`: `/`, `/index.html`, and `/privacy-policy` return 200 with the fixture shell and `Cache-Control: no-cache` and without `immutable` or `max-age=31536000`; an existing hashed `.js` and `.css` (hyphen plus at least eight alphanumeric characters before the extension) return 200 with `Cache-Control: public, max-age=31536000, immutable`; a missing hashed `.js` and `.css` return 404 and a body that is not the fixture shell; `/favicon.png` returns 200 as that file without the immutable cache header; `/api/v2/auth/login` does not return the fixture shell and does not carry that immutable header. Run `python3 scripts/check_frontend_shell_cache.py` and confirm RED against the current nginx config (shell responses lack `no-cache`, and a missing hashed script is the HTML shell).
- [x] 1.2 Update `coffeeshop-frontend/nginx.conf` as described in `design.md`: `Cache-Control: no-cache` on `location = /index.html`, `try_files` fallback for extensionless routes still serving that file, and a regex location for the hashed `.js`/`.css` suffix with `try_files $uri =404` and `Cache-Control: public, max-age=31536000, immutable` on success only. Leave `location /api/` and unhashed files otherwise unchanged. Re-run `python3 scripts/check_frontend_shell_cache.py` and confirm GREEN.
- [x] 1.3 Review the config and the script for duplicated location rules or assertions. Simplify only where the behavior stays the same, then re-run `python3 scripts/check_frontend_shell_cache.py` and confirm it still passes. If there is nothing to simplify, record that and still re-run the script.

## 2. CI gate

- [x] 2.1 Extend `scripts/check_frontend_shell_cache.py` so it also fails when `.github/workflows/frontend-ci.yml` does not run `python3 scripts/check_frontend_shell_cache.py` in the `build` job, when `.github/workflows/ci-cd-staging.yml` does not run it in the `frontend-test` job, or when the `frontend-ci.yml` pull_request path filters omit `scripts/check_frontend_shell_cache.py`. Run the script and confirm RED for those missing workflow references while the nginx assertions from group 1 still pass.
- [x] 2.2 Add those workflow steps and the path filter. Re-run `python3 scripts/check_frontend_shell_cache.py` and confirm GREEN.

## 3. Feature note

- [x] 3.1 Write `obsidian/knowledge/features/revalidate-frontend-shell.md` from `obsidian/templates/feature-note.md`. Record the shell and asset cache behavior, the missing-asset 404, the one-time reload for browsers that already cached the old shell, where `nginx.conf` and the check script live, and the verification command. Link the note from the Features section of `obsidian/INDEX.md`. Verify both files exist and the index link resolves.
