#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
RUNTIME_DIR="${ROOT_DIR}/.tmp"
DEFAULT_CONFIG="${ROOT_DIR}/configs/local.json"
CONFIG_PATH="${1:-${ALERTFLOW_CONFIG:-${DEFAULT_CONFIG}}}"

if [[ "${CONFIG_PATH}" != /* ]]; then
  CONFIG_PATH="$(cd "$(dirname "${CONFIG_PATH}")" && pwd)/$(basename "${CONFIG_PATH}")"
fi

if [[ ! -f "${CONFIG_PATH}" ]]; then
  echo "config file not found: ${CONFIG_PATH}" >&2
  exit 1
fi

ADDR="$(sed -nE 's/^[[:space:]]*"addr"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/p' "${CONFIG_PATH}" | head -n 1)"
if [[ -z "${ADDR}" ]]; then
  echo "config addr is required: ${CONFIG_PATH}" >&2
  exit 1
fi

if [[ "${ADDR}" == :* ]]; then
  PORT="${ADDR#:}"
elif [[ "${ADDR}" == *:* ]]; then
  PORT="${ADDR##*:}"
else
  PORT="${ADDR}"
fi

if [[ ! "${PORT}" =~ ^[0-9]+$ ]]; then
  echo "cannot parse listen port from addr ${ADDR}" >&2
  exit 1
fi

mkdir -p "${RUNTIME_DIR}"
BIN_PATH="${RUNTIME_DIR}/alertflow"
PID_FILE="${RUNTIME_DIR}/backend.pid"
LOG_FILE="${RUNTIME_DIR}/backend.log"

stop_pid() {
  local pid="$1"
  if [[ -z "${pid}" ]]; then
    return
  fi
  if ! kill -0 "${pid}" 2>/dev/null; then
    return
  fi
  kill "${pid}" 2>/dev/null || true
  for _ in {1..20}; do
    if ! kill -0 "${pid}" 2>/dev/null; then
      return
    fi
    sleep 0.1
  done
  kill -9 "${pid}" 2>/dev/null || true
}

if [[ -f "${PID_FILE}" ]]; then
  stop_pid "$(cat "${PID_FILE}")"
fi

if command -v lsof >/dev/null 2>&1; then
  while IFS= read -r pid; do
    stop_pid "${pid}"
  done < <(lsof -tiTCP:"${PORT}" -sTCP:LISTEN 2>/dev/null || true)
fi

(
  cd "${ROOT_DIR}/backend"
  go build -o "${BIN_PATH}" ./cmd/alertflow
)

nohup "${BIN_PATH}" -config "${CONFIG_PATH}" >"${LOG_FILE}" 2>&1 &
BACKEND_PID="$!"
echo "${BACKEND_PID}" >"${PID_FILE}"

HEALTH_URL="${ALERTFLOW_HEALTH_URL:-http://127.0.0.1:${PORT}/healthz}"
for _ in {1..30}; do
  if curl -fsS "${HEALTH_URL}" >/dev/null 2>&1; then
    echo "backend restarted"
    echo "pid: ${BACKEND_PID}"
    echo "config: ${CONFIG_PATH}"
    echo "health: ${HEALTH_URL}"
    echo "log: ${LOG_FILE}"
    exit 0
  fi
  sleep 0.2
done

echo "backend started but health check did not pass: ${HEALTH_URL}" >&2
echo "log: ${LOG_FILE}" >&2
exit 1
