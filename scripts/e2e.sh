#!/usr/bin/env bash
# Sobe MongoDB descartável e a API, e roda o Playwright contra eles.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
name="oficina-e2e-$$"
api_pid=""
cleanup() {
  [ -n "$api_pid" ] && kill "$api_pid" 2>/dev/null || true
  docker rm -f "$name" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT

docker run -d --name "$name" -p 127.0.0.1:27998:27017 mongo:8 --replSet rs0 --bind_ip_all >/dev/null
for _ in $(seq 60); do
  docker exec "$name" mongosh --quiet --eval \
    "try { rs.status() } catch (e) { rs.initiate({_id:'rs0',members:[{_id:0,host:'localhost:27017'}]}) }; if (!db.hello().isWritablePrimary) quit(1)" \
    >/dev/null 2>&1 && break
  sleep 1
done

export E2E_EMAIL=e2e@example.com E2E_PASSWORD=senha-e2e-123
(cd backend && go build -o "$tmp/api" ./cmd/api)
PORT=18081 MONGO_URI="mongodb://127.0.0.1:27998/?directConnection=true" MONGO_DB=oficina_mecanica_test \
  AUTH_COOKIE_SECURE=false ADMIN_BOOTSTRAP_NAME=E2E ADMIN_BOOTSTRAP_EMAIL=$E2E_EMAIL ADMIN_BOOTSTRAP_PASSWORD=$E2E_PASSWORD \
  "$tmp/api" >"$tmp/api.log" 2>&1 &
api_pid=$!
for _ in $(seq 30); do
  curl -sf --noproxy '*' http://127.0.0.1:18081/readyz >/dev/null && break
  sleep 1
done

(cd frontend && API_PROXY_TARGET=http://127.0.0.1:18081 pnpm test:e2e) || { cat "$tmp/api.log"; exit 1; }
