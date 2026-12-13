#!/usr/bin/env bash
set -euo pipefail

# ==============================================================================
# IBSX_BOT — Automated Ubuntu 22.04 / 24.04 Installer (Standalone Telegram Bot)
# Connects remotely to an IBS-Next PostgreSQL database & Sanaei 3X-UI panels
# ==============================================================================

REPO_URL="${REPO_URL:-https://github.com/warmulti/IBSX_BOT.git}"
INSTALL_DIR="${INSTALL_DIR:-/opt/ibsx-bot}"

if [[ $EUID -ne 0 ]]; then
  echo "Please run as root (e.g. sudo bash install-ubuntu.sh)"
  exit 1
fi

echo "============================================================"
echo "  IBSX_BOT — Standalone Telegram Bot Installer for IBS-Next"
echo "============================================================"

# 1. Install base dependencies & Docker if missing
apt-get update -y
apt-get install -y git curl ca-certificates

if ! command -v docker >/dev/null 2>&1; then
  echo "[1/4] Installing Docker..."
  apt-get install -y docker.io docker-compose-v2 || {
    curl -fsSL https://get.docker.com | sh
  }
  systemctl enable --now docker
fi

# 2. Clone or update repository
if [[ -d "$INSTALL_DIR/.git" ]]; then
  echo "[2/4] Updating existing installation in $INSTALL_DIR..."
  git -C "$INSTALL_DIR" pull --ff-only origin main
else
  echo "[2/4] Cloning $REPO_URL to $INSTALL_DIR..."
  git clone "$REPO_URL" "$INSTALL_DIR"
fi

cd "$INSTALL_DIR"

# 3. Configure .env interactively if not present
if [[ ! -f .env ]]; then
  echo "[3/4] Creating .env configuration..."
  read -r -p "IBS-Next PostgreSQL Host/IP (e.g. 46.245.89.37): " DB_HOST
  read -r -p "PostgreSQL Port [5432]: " DB_PORT
  DB_PORT="${DB_PORT:-5432}"
  read -r -p "PostgreSQL User [ibsnext]: " DB_USER
  DB_USER="${DB_USER:-ibsnext}"
  read -r -s -p "PostgreSQL Password: " DB_PASS
  echo ""
  read -r -p "PostgreSQL Database Name [ibsnext]: " DB_NAME
  DB_NAME="${DB_NAME:-ibsnext}"
  read -r -p "Telegram Bot Token (leave blank to read from IBS-Next DB): " BOT_TOKEN
  read -r -p "Admin Telegram Chat IDs (comma-separated, e.g. 123456789): " ADMIN_IDS
  read -r -p "Optional IBS-Next API URL for live Kick [http://${DB_HOST}:8080]: " IBS_API_URL
  IBS_API_URL="${IBS_API_URL:-http://${DB_HOST}:8080}"
  read -r -p "Optional IBS-Next Admin Username [admin]: " IBS_API_USER
  IBS_API_USER="${IBS_API_USER:-admin}"
  read -r -s -p "Optional IBS-Next Admin Password (leave blank to skip API kick): " IBS_API_PASS
  echo ""

  cat > .env <<EOF
DATABASE_URL=postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable
BOT_TOKEN=${BOT_TOKEN}
ADMIN_CHAT_IDS=${ADMIN_IDS}
TG_API_BASE_URL=https://api.telegram.org
TG_PROXY_URL=
IBS_API_URL=${IBS_API_URL}
IBS_API_USER=${IBS_API_USER}
IBS_API_PASS=${IBS_API_PASS}
DB_SETTINGS_SYNC_SEC=30
HEALTH_LISTEN_ADDR=:8090
EOF
  chmod 600 .env
else
  echo "[3/4] Keeping existing $INSTALL_DIR/.env"
fi

# 4. Build & launch container
echo "[4/4] Building and starting IBSX_BOT container..."
docker compose up -d --build
sleep 3
docker logs ibsx-bot --tail 20

echo ""
echo "============================================================"
echo "  IBSX_BOT Installed Successfully!"
echo "  Health Check: curl -s http://127.0.0.1:8090/health"
echo "  Live Logs:    docker logs -f ibsx-bot"
echo "  Config File:  ${INSTALL_DIR}/.env"
echo "============================================================"
