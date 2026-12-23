#!/usr/bin/env bash
# Compila a imagem única e confere site, proxy, cabeçalhos e login contra um MongoDB descartável.
# Com IMAGE definida, usa uma imagem já compilada.
set -euo pipefail
cd "$(dirname "$0")/.."
id="oficina-image-$$"
base=http://127.0.0.1:18082
tmp=$(mktemp -d)
cleanup() {
  docker rm -f "$id-app" "$id-mongo" >/dev/null 2>&1 || true
  docker network rm "$id" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT
fail() { echo "falhou: $1"; docker logs "$id-app" 2>&1 | tail -20; exit 1; }
get() { curl -s --noproxy '*' "$@"; }
status() { get -o /dev/null -w '%{http_code}' "$base$1"; }

image=${IMAGE:-}
if [ -z "$image" ]; then
  image=oficina-mecanica
  docker build -t "$image" .
fi

docker network create "$id" >/dev/null
docker run -d --name "$id-mongo" --network "$id" --network-alias mongo mongo:8 --replSet rs0 --bind_ip_all >/dev/null
for _ in $(seq 60); do
  docker exec "$id-mongo" mongosh --quiet --eval \
    "try { rs.status() } catch (e) { rs.initiate({_id:'rs0',members:[{_id:0,host:'mongo:27017'}]}) }; if (!db.hello().isWritablePrimary) quit(1)" \
    >/dev/null 2>&1 && break
  sleep 1
done

# PORT diferente do padrão, como no Render.
docker run -d --name "$id-app" --network "$id" -p 127.0.0.1:18082:10000 -e PORT=10000 -e APP_ENV=production \
  -e MONGO_URI='mongodb://mongo:27017/?replicaSet=rs0' -e MONGO_DB=oficina_mecanica_test \
  -e ADMIN_BOOTSTRAP_NAME=Teste -e ADMIN_BOOTSTRAP_EMAIL=teste@example.com -e ADMIN_BOOTSTRAP_PASSWORD=senha-de-teste \
  "$image" >/dev/null
for _ in $(seq 30); do
  [ "$(status /readyz)" = 200 ] && break
  sleep 1
done

[ "$(status /readyz)" = 200 ] || fail "/readyz"
[ "$(status /work-orders)" = 200 ] || fail "rota do site"
[ "$(status /assets/nao-existe.js)" = 404 ] || fail "arquivo ausente deveria ser 404"
[ "$(status /api/v1/auth/me)" = 401 ] || fail "proxy da API"
get -D "$tmp/headers" -o "$tmp/index.html" "$base/"
grep -qi '^content-security-policy:' "$tmp/headers" || fail "cabeçalho CSP"
asset=$(grep -o '/assets/[^"]*\.js' "$tmp/index.html" | head -1)
get -D - -o /dev/null "$base$asset" | grep -qi 'immutable' || fail "cache dos arquivos do build"
get -D "$tmp/login" -o /dev/null -H 'Content-Type: application/json' \
  -d '{"email":"teste@example.com","password":"senha-de-teste"}' "$base/api/v1/auth/login"
grep -qi '^set-cookie: __Host-om_session=.*secure' "$tmp/login" || fail "login com cookie __Host- Secure"
status '/api/v1/clients?q=nome-de-cliente' >/dev/null
! docker logs "$id-app" 2>&1 | grep -q nome-de-cliente || fail "a busca não pode ir para o log"
docker logs "$id-app" 2>&1 | grep -q '"route":"/api/v1/clients","status":401' || fail "log da requisição"
[ "$(docker exec "$id-app" id -u)" != 0 ] || fail "o contêiner não deve rodar como root"

docker stop -t 15 "$id-app" >/dev/null
[ "$(docker inspect -f '{{.State.ExitCode}}' "$id-app")" = 0 ] || fail "encerramento limpo"

# Se a API cair, o contêiner precisa parar com erro para a plataforma reiniciá-lo.
docker start "$id-app" >/dev/null
for _ in $(seq 30); do
  [ "$(status /readyz)" = 200 ] && break
  sleep 1
done
docker exec "$id-app" pkill -KILL -f /app/api
[ "$(timeout 15 docker wait "$id-app")" = 1 ] || fail "contêiner deveria parar quando a API cai"
echo "imagem ok"
