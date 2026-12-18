#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PORT="${PORT:-8080}"
URL="http://localhost:${PORT}"

cd "$ROOT_DIR"

if [[ ! -f "boilerplate/.env" ]]; then
  echo "File boilerplate/.env belum ada. Salin dari boilerplate/.env.example lalu isi credential." >&2
  exit 1
fi

cleanup() {
  if [[ -n "${APP_PID:-}" ]] && kill -0 "$APP_PID" 2>/dev/null; then
    kill "$APP_PID" 2>/dev/null || true
    wait "$APP_PID" 2>/dev/null || true
  fi
}
trap cleanup EXIT INT TERM

echo "Menjalankan web app pada ${URL}..."
go run ./boilerplate/webapp &
APP_PID=$!

for _ in {1..60}; do
  if curl -fsS "${URL}/api/health" >/dev/null 2>&1; then
    break
  fi
  if ! kill -0 "$APP_PID" 2>/dev/null; then
    echo "Web app berhenti sebelum health check berhasil." >&2
    wait "$APP_PID"
    exit 1
  fi
  sleep 0.25
done

if ! curl -fsS "${URL}/api/health" >/dev/null 2>&1; then
  echo "Health check timeout: ${URL}/api/health" >&2
  exit 1
fi

echo "Web app aktif: ${URL}"

if command -v xdg-open >/dev/null 2>&1; then
  xdg-open "$URL" >/dev/null 2>&1 &
elif command -v open >/dev/null 2>&1; then
  open "$URL" >/dev/null 2>&1 &
elif command -v start >/dev/null 2>&1; then
  start "" "$URL" >/dev/null 2>&1 &
else
  echo "Browser tidak dapat dibuka otomatis. Buka ${URL} secara manual."
fi

wait "$APP_PID"
