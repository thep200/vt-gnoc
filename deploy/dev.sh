#!/usr/bin/env bash
# Local stack: ./dev.sh up | start | stop | down
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
root="$here/.."
run="$here/.run"
mkdir -p "$run"

load_env() {
  # Values may contain shell metacharacters (the LDAP filter), so do not `source` the file.
  while IFS='=' read -r key value; do
    [[ -z "$key" || "$key" == \#* ]] && continue
    export "$key=$value"
  done <"$here/dev.env"
  [[ -f "$run/jwt.key" ]] || openssl genrsa -out "$run/jwt.key" 2048 2>/dev/null
  openssl rsa -in "$run/jwt.key" -pubout -out "$run/jwt.pub" 2>/dev/null
  export PRIVATE_KEY_B64="$(base64 <"$run/jwt.key" | tr -d '\n')"
  export PUBLIC_KEY_B64="$(base64 <"$run/jwt.pub" | tr -d '\n')"
}

seed_ldap() {
  # The image restarts slapd while it initialises, which can cut a load short, so load until it completes.
  local code
  for _ in $(seq 1 30); do
    code=0
    python3 -I "$here/ldap/gen_seed.py" |
      (cd "$here" && docker compose exec -T ldap ldapadd -c -x -D cn=admin,dc=example,dc=org -w dev-only) \
        >"$run/ldap-seed.log" 2>&1 || code=$?
    # 68: every entry that was not added already exists.
    if [[ $code == 0 || $code == 68 ]]; then return; fi
    sleep 1
  done
  echo "LDAP seed failed, see $run/ldap-seed.log" >&2
  exit 1
}

migrate_db() { # dir database
  local url="postgres://postgres:dev-only@127.0.0.1:55432/$2?sslmode=disable"
  if command -v migrate >/dev/null; then
    migrate -path "$1" -database "$url" up
  else
    go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0 -path "$1" -database "$url" up
  fi
}

start_one() { # name workdir command...
  local name="$1" dir="$2"
  shift 2
  # exec: the recorded pid must be the service itself, or `stop` would leave it running.
  (cd "$dir" && exec nohup "$@" >"$run/$name.log" 2>&1 </dev/null) &
  echo $! >"$run/$name.pid"
}

wait_port() { # name port
  for _ in $(seq 1 60); do
    if (exec 3<>"/dev/tcp/127.0.0.1/$2") 2>/dev/null; then return; fi
    sleep 0.5
  done
  echo "$1 did not open port $2, see $run/$1.log" >&2
  tail -5 "$run/$1.log" >&2
  exit 1
}

stop_all() {
  for pid in "$run"/*.pid; do
    [[ -f "$pid" ]] || continue
    kill "$(cat "$pid")" 2>/dev/null || true
    rm -f "$pid"
  done
}

case "${1:-}" in
up)
  (cd "$here" && docker compose up -d --wait postgres redis && docker compose up -d kafka ldap)
  seed_ldap
  migrate_db "$root/auth/migration" auth_svc
  migrate_db "$root/service-request/migration" service_request
  ;;
start)
  load_env
  stop_all
  (cd "$root/auth" && go build -o "$run/auth-http" ./cmd/http && go build -o "$run/auth-grpc" ./cmd/grpc)
  (cd "$root/service-request" && go build -o "$run/sr-http" ./cmd/http && go build -o "$run/sr-worker" ./cmd/worker)
  [[ -d "$root/web/node_modules" ]] || (cd "$root/web" && npm ci)
  start_one auth-http "$root/auth" "$run/auth-http"
  start_one auth-grpc "$root/auth" "$run/auth-grpc"
  wait_port auth-http "$HTTP_PORT"
  wait_port auth-grpc "$GRPC_PORT"
  start_one sr-http "$root/service-request" "$run/sr-http"
  start_one sr-worker "$root/service-request" "$run/sr-worker"
  wait_port sr-http "$SR_HTTP_PORT"
  start_one web "$root/web" node_modules/.bin/vite --strictPort --host 127.0.0.1
  wait_port web 5173
  echo "web: http://127.0.0.1:5173  logs: $run"
  ;;
stop)
  stop_all
  ;;
down)
  stop_all
  (cd "$here" && docker compose down -v)
  ;;
*)
  echo "usage: $0 up|start|stop|down" >&2
  exit 1
  ;;
esac
