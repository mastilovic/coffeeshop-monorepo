# Design

## Context

See proposal.md for why a cached shell sends `/privacy-policy` to the dashboard. The hosted app is the frontend image: `coffeeshop-frontend/Dockerfile` copies `coffeeshop-frontend/nginx.conf` to `/etc/nginx/conf.d/default.conf` and the Angular browser build to `/usr/share/nginx/html`. Docker and production builds set `outputHashing` to `all`, so scripts and styles are named like `main-VWF5WWI3.js`. The live responses have `ETag` and `Last-Modified` and no `Cache-Control`. Ingress does not add a cache header. `location /` uses `try_files $uri $uri/ /index.html`, so a missing hashed bundle is also returned as the shell with status 200.

## Goals / Non-Goals

**Goals:**

- Meet `specs/frontend-shell-cache/spec.md` by changing that one nginx config.
- Prove the headers and status codes with a real nginx process, including the internal redirect that serves client routes as `index.html`.

**Non-Goals:**

- Angular route changes, `ng serve`, ingress cache config, or a service worker.
- Purging shells already stored by browsers.
- Changing the `/api/` proxy target or headers beyond leaving them off the static cache policy.

## Decisions

### Revalidate the shell with `Cache-Control: no-cache`

`no-cache` allows storage and requires a conditional request. The existing `ETag` and `Last-Modified` can answer that with 304. `no-store` would skip that. `max-age=0` alone is a weaker match for the spec string.

Put the header on `location = /index.html`. Keep `location /` as `try_files $uri $uri/ /index.html` so `/`, `/index.html`, and extensionless routes such as `/privacy-policy` are served from that exact location. An exact match outranks a regex, so the shell does not pick up the asset cache header.

### Immutable cache only for fingerprinted scripts and styles

Match filenames that end in a hyphen plus at least eight alphanumeric characters and `.js` or `.css` (the Angular hashed form: `main-VWF5WWI3.js`, `styles-ABCD1234.css`). On a successful response, set `Cache-Control: public, max-age=31536000, immutable`.

Use `try_files $uri =404` in that location so a missing hashed file does not fall through to the shell. Do not use `add_header ... always`: nginx then attaches the immutable header only to success statuses, and a 404 stays uncached as immutable.

Alternative considered: treat every `.js` and `.css` file as immutable. Rejected because an unhashed file added later would stick in browsers for a year. The Docker and production builds already hash every script and stylesheet.

### Leave unhashed files and `/api/` on their current locations

`favicon.png` and other files that do not match the hash pattern stay on `location /` and get no immutable header. `location /api/` stays the more specific proxy to `http://backend:8080`. The check does not need a backend: a proxied path must not return the fixture shell and must not carry the immutable cache header (a 502 from a refused proxy is enough).

### Test through nginx, not by reading the config text

Add `scripts/check_frontend_shell_cache.py` (stdlib only, same style as `scripts/check_mobile_ci_java_pin.py`). It starts `nginx:alpine` with the repo `nginx.conf` and a fixture tree (`index.html` with a unique marker, one hashed `.js`, one hashed `.css`, `favicon.png`), then requests `/`, `/index.html`, `/privacy-policy`, the hashed files, a missing hashed `.js` and `.css`, `/favicon.png`, and `/api/v2/auth/login`.

Run it from the `build` job in `.github/workflows/frontend-ci.yml` and from the `frontend-test` job in `.github/workflows/ci-cd-staging.yml`. Add `scripts/check_frontend_shell_cache.py` to the pull_request path filters of `frontend-ci.yml` so an edit to the check itself runs CI. `ubuntu-latest` can run Docker; the script shells out to `docker run`.

## Risks / Trade-offs

- [Browsers that already hold a heuristically fresh old `index.html` will not ask for this config until that entry expires or the user reloads] → Say so in the feature note. One reload after this image is deployed is enough; later deploys revalidate.
- [A regex location that is too broad caches the wrong file for a year] → Match only the hyphen-plus-hash suffix, and cover a hashed file plus `favicon.png` in the check.
- [SPA fallback and the shell header are different locations, so a client route can stay 200 while missing `no-cache`] → The check requests `/privacy-policy`, not only `/index.html`.
- [The check needs Docker] → Frontend CI and the staging workflow already run on `ubuntu-latest`, which provides Docker. The script fails with a clear message when `docker` is missing.

## Migration Plan

Deploy a new frontend image through the existing staging workflow. Roll back by deploying the previous image. No data migration. After the new image is up, reload `https://app.kafenerija.online/privacy-policy` once so any browser still holding the old shell replaces it.
