# Deploy Sistem Antrian ke VPS Ubuntu 22.04
> **Dengan install Go + Node.js di VPS.** Build langsung di server.

---

## 1. Install Dependencies

```bash
sudo apt update && sudo apt upgrade -y

# PostgreSQL
sudo apt install postgresql postgresql-contrib -y

# Go 1.21+
sudo apt install golang-go -y

# Node.js 20 via nvm
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.1/install.sh | bash
source ~/.bashrc
nvm install 20
nvm use 20

# Nginx
sudo apt install nginx git -y
```

---

## 2. Clone & Setup

```bash
cd /opt
sudo mkdir sistem-antrian && sudo chown $USER:$USER sistem-antrian
cd sistem-antrian

# Clone repo (ganti dengan URL repo Anda)
git clone https://github.com/user/repo.git .

# Atau copy manual dari lokal:
# rsync -avz --exclude 'node_modules' --exclude '.git' /path/to/project/ user@vps:/opt/sistem-antrian/
```

---

## 3. Database

```bash
sudo systemctl enable postgresql --now

sudo -u postgres psql -c "CREATE DATABASE ppdb_smk;"
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'password_anda';"

# Import migration
sudo -u postgres psql -d ppdb_smk -f ppdb-smk-backend/database/migration.sql
```

---

## 4. Konfigurasi Backend

```bash
cd ppdb-smk-backend

cat > .env << EOF
SERVER_PORT=8085
SERVER_MODE=release

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password_anda
DB_NAME=ppdb_smk
DB_SSL_MODE=disable

JWT_SECRET=$(openssl rand -hex 32)
JWT_EXPIRE_HOURS=24

UPLOAD_MAX_SIZE=2097152
UPLOAD_ALLOWED_EXTENSIONS=pdf,jpg,jpeg,png
UPLOAD_DIR=./uploads

SCHOOL_NAME=SMK Negeri 1
SCHOOL_ADDRESS=Jl. Pendidikan No. 123
SCHOOL_YEAR=2026/2027
EOF

mkdir -p uploads/ijazah uploads/kk
go build -o ppdb-server ./cmd/api/
```

---

## 5. Build Frontend

```bash
cd ../ppdb-smk-frontend

npm install
npm run build
```

---

## 6. Systemd Service

```bash
sudo tee /etc/systemd/system/sistem-antrian.service > /dev/null << EOF
[Unit]
Description=Sistem Antrian Backend
After=network.target postgresql.service

[Service]
Type=simple
User=root
WorkingDirectory=/opt/sistem-antrian/ppdb-smk-backend
ExecStart=/opt/sistem-antrian/ppdb-smk-backend/ppdb-server
Restart=always
RestartSec=5
EnvironmentFile=/opt/sistem-antrian/ppdb-smk-backend/.env

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable sistem-antrian --now
```

---

## 7. Nginx Reverse Proxy

```bash
sudo tee /etc/nginx/sites-available/sistem-antrian > /dev/null << EOF
server {
    listen 80;
    server_name _;

    root /opt/sistem-antrian/ppdb-smk-frontend/dist;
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

sudo ln -sf /etc/nginx/sites-available/sistem-antrian /etc/nginx/sites-enabled/
sudo rm -f /etc/nginx/sites-enabled/default
sudo nginx -t && sudo systemctl restart nginx
```

---

## 8. Firewall

```bash
sudo ufw allow 22/tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

---

## 9. Verifikasi

```bash
systemctl status sistem-antrian nginx postgresql

curl http://localhost:8085/api/settings
curl http://localhost/
```

---

## 10. HTTPS (opsional)

```bash
sudo apt install certbot python3-certbot-nginx -y
sudo certbot --nginx -d domain-anda.com
```

---

## Update / Redeploy

```bash
cd /opt/sistem-antrian
git pull

# Backend
cd ppdb-smk-backend
go build -o ppdb-server ./cmd/api/
sudo systemctl restart sistem-antrian

# Frontend
cd ../ppdb-smk-frontend
npm install
npm run build
```

---

## Akses

| | |
|---|---|
| URL | `http://ip-vps` |
| Login Admin | `admin` / `admin123` |
| Login Petugas | `petugas_tkj` / `password123` |

---

## Struktur VPS

```
/opt/sistem-antrian/
├── ppdb-smk-backend/
│   ├── ppdb-server       # binary Go
│   ├── .env
│   ├── uploads/
│   └── database/
│       └── migration.sql
├── ppdb-smk-frontend/
│   └── dist/             # hasil build
├── deploy.sh
├── install.sh
└── DEPLOYTOVPS.md
```

---

## Perintah Umum di VPS

```bash
systemctl status sistem-antrian     # Cek status backend
journalctl -u sistem-antrian -f    # Lihat log backend
systemctl restart sistem-antrian   # Restart backend
systemctl restart nginx            # Restart nginx
```
