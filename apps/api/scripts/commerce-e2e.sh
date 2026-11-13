#!/usr/bin/env bash
set -euo pipefail

api_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
web_dir=${REAL_E2E_WEB_DIR:-"$api_dir/../web"}
if [[ -z "$web_dir" || ! -f "$web_dir/package.json" ]]; then
  echo "REAL_E2E_WEB_DIR must point to the trendmerch frontend checkout" >&2
  exit 2
fi

run_id="${RANDOM}_$$"
db_name="trendmerch_e2e_${run_id}"
container="trendmerch-e2e-${run_id}"
db_password="e2e-${run_id}"
jwt_secret="e2e-jwt-${run_id}-local-only"
api_port=${REAL_E2E_API_PORT:-18081}
fixture_file=$(mktemp)
api_log=$(mktemp)
migration_file=$(mktemp)
api_binary=$(mktemp)
chmod 600 "$fixture_file" "$api_log" "$migration_file" "$api_binary"
api_pid=""

cleanup() {
  status=$?
  trap - EXIT INT TERM
  if [[ -n "$api_pid" ]]; then kill "$api_pid" 2>/dev/null || true; wait "$api_pid" 2>/dev/null || true; fi
  docker rm -f "$container" >/dev/null 2>&1 || true
  rm -f "$fixture_file" "$api_log" "$migration_file" "$api_binary"
  exit "$status"
}
trap cleanup EXIT INT TERM

if timeout 2 bash -c 'exec 9<>"/dev/tcp/127.0.0.1/$1"' _ "$api_port" 2>/dev/null; then
  echo "[commerce-e2e] API port $api_port is already in use; refusing to reuse or terminate the listener" >&2
  exit 1
fi

echo "[commerce-e2e] starting disposable PostgreSQL"
if ! timeout 45 docker run -d --name "$container" -e POSTGRES_DB="$db_name" -e POSTGRES_USER=e2e -e POSTGRES_PASSWORD="$db_password" -p 127.0.0.1::5432 postgres:16-alpine; then
  echo "[commerce-e2e] PostgreSQL container failed to start within 45 seconds" >&2
  exit 1
fi
echo "[commerce-e2e] waiting for PostgreSQL readiness"
ready=false
for _ in $(seq 1 45); do
  if timeout 3 docker exec "$container" psql -v ON_ERROR_STOP=1 -U e2e -d "$db_name" -c 'SELECT 1' >/dev/null 2>&1; then ready=true; break; fi
  sleep 1
done
if [[ "$ready" != true ]]; then echo "[commerce-e2e] PostgreSQL was not ready within 45 seconds" >&2; docker logs --tail 40 "$container" >&2 || true; exit 1; fi
db_port=$(docker port "$container" 5432/tcp | sed 's/.*://')
echo "[commerce-e2e] applying migrations and deterministic fixtures"
# Apply every ordered Up section, including PL/pgSQL blocks, to the disposable DB.
# Production uses Goose's version table; this fresh test database needs no replay.
for migration in "$api_dir"/db/migrations/*.sql; do
  awk '/^-- \+goose Up$/ { up=1; next } /^-- \+goose Down$/ { exit } up' "$migration"
done > "$migration_file"
timeout 30 docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U e2e -d "$db_name" < "$migration_file" >/dev/null

export DATABASE_URL="" DATABASE_MIGRATION_URL=""
export APP_ENV=test SMS_OTP_ENABLED=false SMTP_HOST="" PATHAO_ENABLED=false SENTRY_DSN=""
export TRENDMERCH_DB_HOST=127.0.0.1 TRENDMERCH_DB_PORT="$db_port" TRENDMERCH_DB_DATABASE="$db_name"
export TRENDMERCH_DB_USERNAME=e2e TRENDMERCH_DB_PASSWORD="$db_password" TRENDMERCH_DB_SSLMODE=disable
export TRENDMERCH_DB_SCHEMA=public REAL_E2E_ALLOW_DATABASE="$db_name" JWT_SECRET="$jwt_secret" JWT_TTL=1h
export PORT="$api_port" CORS_ALLOWED_ORIGINS=http://127.0.0.1:3101 GOCACHE="${GOCACHE:-/tmp/trendmerch-e2e-go-cache}"

(cd "$api_dir" && go run ./cmd/e2e-fixture) > "$fixture_file"
echo "[commerce-e2e] building Go API"
(cd "$api_dir" && go build -o "$api_binary" ./cmd/api)
chmod 700 "$api_binary"
echo "[commerce-e2e] starting Go API"
(cd /tmp && exec "$api_binary") > "$api_log" 2>&1 &
api_pid=$!
for _ in $(seq 1 60); do
  if curl --fail --silent "http://127.0.0.1:${api_port}/health" >/dev/null; then break; fi
  if ! kill -0 "$api_pid" 2>/dev/null; then echo "API exited during startup" >&2; sed -n '1,80p' "$api_log" >&2; exit 1; fi
  sleep 1
done
curl --fail --silent "http://127.0.0.1:${api_port}/health" >/dev/null

fixture_lines=$(node -e '
const fs = require("fs");
try {
  const fixture = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  const keys = ["admin_token", "customer_token", "product_slug", "variant_id"];
  if (!keys.every((key) => typeof fixture[key] === "string" && fixture[key].length > 0)) {
    throw new Error("missing fixture field");
  }
  for (const key of keys) console.log(fixture[key]);
} catch {
  console.error("invalid commerce E2E fixture metadata");
  process.exit(1);
}' "$fixture_file")
readarray -t fixture <<< "$fixture_lines"
echo "[commerce-e2e] running real Playwright lifecycle suite"
cd "$web_dir"
REAL_E2E_API_BASE_URL="http://127.0.0.1:${api_port}" REAL_E2E_ADMIN_TOKEN="${fixture[0]}" REAL_E2E_CUSTOMER_TOKEN="${fixture[1]}" REAL_E2E_PRODUCT_SLUG="${fixture[2]}" REAL_E2E_VARIANT_ID="${fixture[3]}" npm run test:e2e:real
