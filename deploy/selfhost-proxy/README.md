# Multica behind a reverse proxy (sub-path deployment)

If you want to serve Multica behind nginx under a sub-path like
`https://your-domain.com/multica/`, follow this guide.

## Architecture

```
Browser ─→ nginx (port 80/443)
                │
                ├── /multica/ ──────────→ frontend (:3000/multica/)
                ├── /multica/api/ ──────→ backend (:8080) [strip /multica]
                ├── /multica/auth/ ─────→ backend (:8080) [strip /multica]
                ├── /multica/uploads/ ──→ backend (:8080) [strip /multica]
                └── /multica/ws ────────→ backend (:8080) [strip /multica]
```

## Steps

### 1. Build the frontend with basePath

```bash
chmod +x deploy/selfhost-proxy/deploy.sh
./deploy/selfhost-proxy/deploy.sh
```

This builds the frontend image with `basePath: '/multica'` baked in at compile
time, so all routes and asset URLs are correctly prefixed.

### 2. Configure nginx

Include the nginx config snippet in your server block:

```nginx
server {
    listen 80;
    server_name your-domain.com;

    # … your other locations …

    include /path/to/multica/deploy/selfhost-proxy/nginx-multica.conf;
}
```

### 3. Update .env

Copy the example and adjust for your domain:

```bash
cp deploy/selfhost-proxy/.env.multica.example .env
# Edit .env — set FRONTEND_ORIGIN and MULTICA_APP_URL
```

Then restart the backend:

```bash
docker compose -f docker-compose.selfhost.yml up -d backend
```

### 4. Verify

```
curl http://your-domain.com/multica/login          # should return 200
curl http://your-domain.com/multica/api/config      # should return JSON
curl http://your-domain.com/multica/api/health      # should return {"status":"ok"}
```

## Why nginx routes some paths to backend directly?

The client-side JavaScript bundle makes API calls to `/api/…`, `/auth/…`,
`/uploads/…`, and WebSocket connections to `/ws`. When served under basePath,
these become `/multica/api/…` etc. We route them directly to the backend
through nginx (with `/multica` prefix stripped) instead of relying on Next.js
server-side rewrites, for reliability and to avoid adding another hop through
the Node.js layer for pure API traffic.
