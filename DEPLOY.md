# Deploy Sistem Antrian ke VPS Ubuntu 22.04

> **Tidak perlu install Node.js / Go di VPS.** Build dilakukan di laptop lokal.

## Cara Deploy

```bash
# Di laptop/PC lokal (1 kali)
./deploy.sh root ip-vps

# Contoh:
./deploy.sh root 192.168.1.100
```

Script otomatis:
1. Build backend (Go -> Linux binary)
2. Build frontend (Vite -> dist/)
3. Copy binary + dist + install script ke VPS
4. Jalankan `install.sh` di VPS (install PostgreSQL + Nginx + setup service)

---

## Yang di-install di VPS

Hanya **PostgreSQL** + **Nginx** (tanpa Go, tanpa Node.js).

---

## Update / Redeploy

```bash
# Build ulang & copy ke VPS
./deploy.sh root ip-vps
```

Atau manual:
```bash
# Build lokal
cd ppdb-smk-backend && GOOS=linux go build -o ppdb-server cmd/api/main.go && cd ..
cd ppdb-smk-frontend && npm run build && cd ..

# Copy ke VPS
scp ppdb-smk-backend/ppdb-server root@vps:/opt/sistem-antrian/ppdb-smk-backend/
rsync -avz ppdb-smk-frontend/dist/ root@vps:/opt/sistem-antrian/ppdb-smk-frontend/dist/

# Restart di VPS
ssh root@vps "systemctl restart sistem-antrian"
```

---

## Perintah di VPS

```bash
# Status
systemctl status sistem-antrian nginx postgresql

# Log backend
journalctl -u sistem-antrian -f

# Restart
systemctl restart sistem-antrian
systemctl restart nginx
```

---

## Akses

| | |
|---|---|
| URL | `http://ip-vps` |
| Login | `admin` / `admin123` |

---

## Struktur di VPS

```
/opt/sistem-antrian/
├── ppdb-smk-backend/
│   ├── ppdb-server      # binary
│   └── .env
├── ppdb-smk-frontend/
│   └── dist/
└── install.sh
```
