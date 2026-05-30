#!/bin/bash
# ============================================
# Sistem Antrian - Install di VPS
# Hanya install: PostgreSQL, Nginx, systemd
# Tidak perlu Node.js / Go
# ============================================

set -e

APP_DIR="/opt/sistem-antrian"
BACKEND_DIR="$APP_DIR/ppdb-smk-backend"
FRONTEND_DIR="$APP_DIR/ppdb-smk-frontend"
DB_NAME="ppdb_smk"
DB_USER="postgres"

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'
log() { echo -e "${GREEN}[✓]${NC} $1"; }
err() { echo -e "${RED}[✗]${NC} $1"; exit 1; }

echo "============================================"
echo "  Sistem Antrian - VPS Install"
echo "============================================"

# ---- 1. Install dependencies (minimal) ----
log "Install PostgreSQL + Nginx..."
apt update -qq
apt install -y postgresql postgresql-contrib nginx > /dev/null 2>&1

# ---- 2. Setup Database ----
log "Setup PostgreSQL..."
systemctl enable postgresql --now

DB_EXISTS=$(sudo -u postgres psql -tAc "SELECT 1 FROM pg_database WHERE datname='$DB_NAME'" 2>/dev/null || echo "")
if [ "$DB_EXISTS" != "1" ]; then
    sudo -u postgres psql -c "CREATE DATABASE $DB_NAME;" 2>/dev/null || true
    log "Database $DB_NAME dibuat"
fi

# Password postgres
read -s -p "Password untuk postgres: " PG_PASS
echo
if [ -n "$PG_PASS" ]; then
    sudo -u postgres psql -c "ALTER USER postgres PASSWORD '$PG_PASS';" 2>/dev/null || true
fi

# Import migration
sudo -u postgres psql -d "$DB_NAME" -f "$BACKEND_DIR/database/migration.sql" 2>/dev/null || true
log "Database siap"

# ---- 3. Update .env ----
log "Update .env..."
sed -i "s/DB_PASSWORD=.*/DB_PASSWORD=$PG_PASS/" "$BACKEND_DIR/.env" 2>/dev/null || true
sed -i "s/SERVER_MODE=.*/SERVER_MODE=release/" "$BACKEND_DIR/.env" 2>/dev/null || true

# Generate random JWT secret if default
if grep -q "change-this-secret" "$BACKEND_DIR/.env" 2>/dev/null; then
    NEW_SECRET=$(openssl rand -hex 32)
    sed -i "s/JWT_SECRET=.*/JWT_SECRET=$NEW_SECRET/" "$BACKEND_DIR/.env"
fi

# ---- 4. Systemd Service ----
log "Setup systemd..."
tee /etc/systemd/system/sistem-antrian.service > /dev/null << EOF
[Unit]
Description=Sistem Antrian Backend
After=network.target postgresql.service

[Service]
Type=simple
User=root
WorkingDirectory=$BACKEND_DIR
ExecStart=$BACKEND_DIR/ppdb-server
Restart=always
RestartSec=5
EnvironmentFile=$BACKEND_DIR/.env

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable sistem-antrian
systemctl restart sistem-antrian
log "Service started"

# ---- 5. Nginx ----
log "Setup Nginx..."
tee /etc/nginx/sites-available/sistem-antrian > /dev/null << EOF
server {
    listen 80;
    server_name _;

    root $FRONTEND_DIR/dist;
    index index.html;

    location /api/ {
        proxy_pass http://127.0.0.1:8085;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
    }

    location /uploads/ {
        proxy_pass http://127.0.0.1:8085;
        proxy_set_header Host \$host;
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }

    client_max_body_size 10M;
}
EOF

ln -sf /etc/nginx/sites-available/sistem-antrian /etc/nginx/sites-enabled/
rm -f /etc/nginx/sites-enabled/default
nginx -t && systemctl restart nginx
log "Nginx siap"

# ---- 6. Firewall ----
ufw allow 22/tcp 2>/dev/null || true
ufw allow 80/tcp 2>/dev/null || true

# ---- 7. Verifikasi ----
echo ""
echo "============================================"

systemctl is-active --quiet sistem-antrian && log "Backend   : OK" || log "Backend   : FAIL"
systemctl is-active --quiet nginx && log "Nginx     : OK" || log "Nginx     : FAIL"
systemctl is-active --quiet postgresql && log "PostgreSQL: OK" || log "PostgreSQL: FAIL"

echo ""
echo "Akses: http://$(curl -s ifconfig.me 2>/dev/null || echo 'VPS_IP')"
echo "Login: admin / admin123"
echo "============================================"
echo ""
echo "Cek log  : journalctl -u sistem-antrian -f"
echo "Restart  : systemctl restart sistem-antrian"
echo "Rebuild* : copy ulang ppdb-server + dist/ lalu restart service"
