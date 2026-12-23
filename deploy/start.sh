#!/bin/sh
# Sobe a API e o nginx no mesmo contêiner. Se um dos dois parar, encerra o outro.
set -eu

export API_UPSTREAM="127.0.0.1:$API_PORT"
# Só o nginx local fala com a API, então o X-Real-IP que ele define é confiável.
PORT=$API_PORT TRUST_PROXY=true /app/api &
api=$!
/docker-entrypoint.sh nginx -g 'daemon off;' &
web=$!

stop() {
  kill -QUIT "$web" 2>/dev/null || true
  kill -TERM "$api" 2>/dev/null || true
  wait "$web" "$api" 2>/dev/null || true
}
trap 'stop; exit 0' TERM INT

while kill -0 "$api" 2>/dev/null && kill -0 "$web" 2>/dev/null; do
  sleep 1
done
stop
exit 1
