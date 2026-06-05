# Multica Deploy Script — build & deploy with basePath

set -e

echo "=== 1. Build frontend with basePath='/multica' ==="
cd "$(dirname "$0")/.."
docker compose -f docker-compose.selfhost.yml \
  -f docker-compose.selfhost.build.yml \
  build frontend

echo ""
echo "=== 2. Replace running frontend container ==="
docker stop multica-frontend-1 2>/dev/null || true
docker rm multica-frontend-1 2>/dev/null || true
docker run -d \
  --name multica-frontend-1 \
  --network multica_default \
  -p 127.0.0.1:3000:3000 \
  --restart unless-stopped \
  multica-web:dev

echo ""
echo "=== 3. Verify ==="
sleep 3
curl -s -o /dev/null -w "Login page: %{http_code}\n" http://localhost:3000/multica/login
curl -s -o /dev/null -w "API config: %{http_code}\n" http://localhost:3000/multica/api/config

echo ""
echo "=== Done ==="
echo "Make sure your reverse proxy (nginx) includes the rules from:"
echo "  deploy/selfhost-proxy/nginx-multica.conf"
