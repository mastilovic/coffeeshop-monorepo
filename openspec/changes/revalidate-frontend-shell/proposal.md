# Proposal

## Why

A browser that still has an older Find web shell cached treats `/privacy-policy` as an unknown path. The signed-in catch-all then sends that visit to `/dashboard`, so the public privacy policy never appears. The current shell is already deployed; `coffeeshop-frontend/nginx.conf` sends `index.html` with no `Cache-Control`, so browsers keep the previous shell under heuristic caching.

## What Changes

- Serve the SPA shell (`index.html`, including extensionless routes such as `/privacy-policy`) with `Cache-Control: no-cache` so the browser revalidates it before reuse.
- Serve fingerprinted build assets (hashed `.js` and `.css` from the Docker/production Angular build) with a long immutable cache.
- Return 404 for a missing fingerprinted `.js` or `.css` file instead of the HTML shell.
- Leave the `/api/` proxy, unhashed static files, and Angular routes unchanged.

## Capabilities

### New Capabilities

- `frontend-shell-cache`: HTTP caching and fallback behavior for the nginx-served Find web shell and its fingerprinted assets.

### Modified Capabilities

- None. The public privacy-policy route already exists in the current shell; this change is about which shell the browser runs.

## Impact

- `coffeeshop-frontend/nginx.conf`, copied into the frontend image by `coffeeshop-frontend/Dockerfile` and served at `app.kafenerija.online`.
- A new stdlib check under `scripts/` that runs that config in nginx, plus a Frontend CI step that runs the check.
- No Angular route, API, or ingress changes. `ng serve` is out of scope.
- Browsers that already stored the old shell stay on it until they revalidate once. This change does not remotely purge those caches.
