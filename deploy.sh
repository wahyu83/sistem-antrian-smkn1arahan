#!/bin/bash
# ============================================
# Sistem Antrian - Deploy ke VPS (NO Node.js/Go)
# Jalankan dari laptop lokal
# ============================================

set -e

VPS_USER="${1:-root}"
VPS_IP="$2"
VPS_PATH="/opt/sistem-antrian"

if [ -z "$VPS_IP" ]; then
    echo "Usage: ./deploy.sh user vps-ip"
    echo "Example: ./deploy.sh root 192.168.1.100"
    exit 1
fi

BACKEND_DIR="ppdb-smk-backend"
FRONTEND_DIR="ppdb-smk-frontend"

echo "============================================"
echo "  Sistem Antrian - Deploy ke VPS"
echo "============================================"

# ---- 1. Build Backend untuk Linux ----
echo "[1/4] Build backend (Go -> Linux)..."
cd "$BACKEND_DIR"
GOOS=linux GOARCH=amd64 go build -o ppdb-server cmd/api/main.go
echo "  -> ppdb-server siap"
cd ..

# ---- 2. Build Frontend ----
echo "[2/4] Build frontend (Vite)..."
cd "$FRONTEND_DIR"
npm run build --silent 2>/dev/null
echo "  -> dist/ siap"
cd ..

# ---- 3. Copy ke VPS ----
echo "[3/4] Copy file ke VPS..."
rsync -avz --progress \
    --exclude 'node_modules' \
    --exclude '.git' \
    --exclude '*.go' \
    "$BACKEND_DIR/ppdb-server" \
    "$BACKEND_DIR/.env" \
    "$BACKEND_DIR/database" \
    "$FRONTEND_DIR/dist" \
    "$VPS_USER@$VPS_IP:$VPS_PATH/"

# Copy install script
rsync -avz --progress \
    install.sh \
    "$VPS_USER@$VPS_IP:$VPS_PATH/"

echo "  -> File tercopy"

# ---- 4. Jalankan install script di VPS ----
echo "[4/4] Install di VPS..."
ssh "$VPS_USER@$VPS_IP" "cd $VPS_PATH && chmod +x install.sh && sudo ./install.sh"

echo ""
echo "============================================"
echo "  DEPLOY SELESAI"
echo "============================================"
echo "Akses: http://$VPS_IP"
echo "Login: admin / admin123"
