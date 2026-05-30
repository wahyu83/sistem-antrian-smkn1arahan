# PRD FINAL - Aplikasi Antrian Tiketing PPDB SMK (Jalur Dokumen)

## Dokumen Persyaratan Produk (Product Requirements Document)

| **Versi** | 2.0 |
|---|---|
| **Tanggal** | 2026 |
| **Status** | Final |
| **Aplikasi** | Sistem Antrian Tiketing PPDB SMK |
| **Platform** | Web (Go + Vue.js + PostgreSQL) |

---

## Daftar Isi

1. [Pendahuluan](#1-pendahuluan)
2. [Gambaran Umum Sistem](#2-gambaran-umum-sistem)
3. [Alur Aplikasi (App Flow)](#3-alur-aplikasi-app-flow)
4. [Fitur Fungsional (Core Features)](#4-fitur-fungsional-core-features)
5. [Struktur Database Final (PostgreSQL)](#5-struktur-database-final-postgresql)
6. [Implementasi Backend (Go)](#6-implementasi-backend-go)
7. [Implementasi Frontend (Vue.js)](#7-implementasi-frontend-vuejs)
8. [API Endpoint](#8-api-endpoint)
9. [User Interface (UI) Final](#9-user-interface-ui-final)
10. [Non-Functional Requirements](#10-non-functional-requirements)
11. [Prioritas & Timeline Pengembangan](#11-prioritas--timeline-pengembangan)
12. [Glosarium](#12-glosarium)

---

## 1. Pendahuluan

### 1.1 Latar Belakang
PPDB SMK memiliki karakteristik unik yaitu banyaknya kompetensi keahlian (8-15 jurusan) dengan kuota terbatas per rombel. Proses pendaftaran membutuhkan antrian yang terorganisir untuk menghindari penumpukan dan memastikan setiap pendaftar mendapatkan pelayanan yang adil.

**Tidak ada proses tes akademik atau tes bakat** — sistem murni untuk verifikasi dan input dokumen.

### 1.2 Tujuan Proyek
- Membangun aplikasi antrian digital berbasis web untuk PPDB SMK.
- Memisahkan antrian per kompetensi keahlian.
- Mencatat data pendaftar dan verifikasi kelengkapan dokumen.
- Menyediakan monitor antrian untuk ruang tunggu.
- Menghasilkan laporan rekap pendaftaran.

### 1.3 Ruang Lingkup

| **Termasuk** | **Tidak Termasuk** |
|---|---|
| Ambil antrian per kompetensi keahlian | Tes akademik / bakat |
| Input data dokumen pendaftar | Pembayaran online |
| Verifikasi berkas (checklist) | Integrasi Dapodik |
| Upload scan dokumen (ijazah, KK) | Aplikasi mobile native |
| Monitor antrian (big screen) | Notifikasi WhatsApp otomatis (opsional, phase 2) |
| Laporan rekap per hari/kompetensi | |

### 1.4 Target Pengguna

| **Role** | **Jumlah** | **Akses** |
|---|---|---|
| Calon Siswa / Orang Tua | Tidak terbatas | Ambil antrian, cek status |
| Petugas Loket | 1-3 per kompetensi | Panggil antrian, input data |
| Admin | 1-2 orang | Manajemen data, laporan |

### 1.5 Teknologi

| **Lapisan** | **Teknologi** | **Versi** |
|---|---|---|
| Backend | Go (Golang) | 1.21+ |
| Framework Backend | Gin / Echo | Latest |
| Database | PostgreSQL | 15+ |
| Frontend Framework | Vue.js | 3.x |
| UI Library | TailwindCSS / Vuetify | 3.x |
| State Management | Pinia | Latest |
| Build Tool | Vite | Latest |
| ORM | GORM | Latest |
| Auth | JWT | - |
| File Storage | Local / MinIO | - |

---

## 2. Gambaran Umum Sistem

### 2.1 Arsitektur Sistem (Go + Vue.js + PostgreSQL)

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client (Browser)                        │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │ Vue.js SPA   │  │ Vue.js SPA   │  │ Vue.js SPA   │          │
│  │ (Public)     │  │ (Petugas)    │  │ (Admin)      │          │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘          │
└─────────┼──────────────────┼──────────────────┼─────────────────┘
          │                  │                  │
          │      REST API (JSON)                 │
          ▼                  ▼                  ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Go Backend (Gin/Echo)                       │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  Middleware (Auth, CORS, Logger, Recovery)              │    │
│  │  Router → Controller → Service → Repository             │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
          │
          ▼
┌─────────────────────────────────────────────────────────────────┐
│                      PostgreSQL Database                        │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────┐   │
│  │kompetensi│  │ antrian  │  │ users    │  │ histori      │   │
│  └──────────┘  └──────────┘  └──────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────────────┘
          │
          ▼
┌─────────────────────────────────────────────────────────────────┐
│                      File Storage (Local)                       │
│                    /uploads/ijazah/, /uploads/kk/               │
└─────────────────────────────────────────────────────────────────┘
```

### 2.2 Keunggulan Arsitektur Ini

| **Aspek** | **Keunggulan** |
|---|---|
| **Performance** | Go memiliki concurrency tinggi dan kecepatan eksekusi cepat |
| **Real-time** | Mudah diintegrasikan dengan WebSocket untuk polling real-time |
| **Type Safety** | Go dan TypeScript (Vue) memberikan type safety |
| **Scalability** | Go goroutine menangani ribuan koneksi simultan |
| **Frontend Responsif** | Vue.js dengan komponen reaktif dan SPA experience |

### 2.3 Konsep Dasar Antrian

| **Konsep** | **Penjelasan** |
|---|---|
| Per Kompetensi Keahlian | Setiap KK memiliki antrian sendiri (TKJ, RPL, MM, dst) |
| Nomor Antrian | Format `{KODE}-{YYMMDD}-{URUT:04d}` → `TKJ-250201-0025` |
| Reset Harian | Counter kembali ke 1 setiap hari baru (cron job) |
| Kuota | Kapasitas maksimal per KK (contoh: 72 siswa) |
| Status | waiting → called → processing → done / skip |

---

## 3. Alur Aplikasi (App Flow)

### 3.1 Flowchart Utama

```mermaid
flowchart TD
    START([Mulai]) --> LANDING[Halaman Utama PPDB - Vue SPA]
    LANDING --> PILIH_KK[Pilih Kompetensi Keahlian]
    PILIH_KK --> API_CEK[API: GET /api/kompetensi/:kode]
    API_CEK --> CEK_KUOTA{Kuota Tersisa?}
    
    CEK_KUOTA -->|Kuota Habis| TAMPIL_PENUH[Tampilkan: Kuota Penuh]
    TAMPIL_PENUH --> LANDING
    
    CEK_KUOTA -->|Kuota Tersisa| FORM_AMBIL[Form Ambil Antrian - Vue Component]
    FORM_AMBIL --> VALIDASI_NISN{Validasi NISN}
    
    VALIDASI_NISN -->|Sudah Terdaftar| ERROR_DUPLIKAT[Tampilkan: NISN sudah ada]
    ERROR_DUPLIKAT --> FORM_AMBIL
    
    VALIDASI_NISN -->|Valid| API_AMBIL[POST /api/antrian/ambil]
    API_AMBIL --> GENERATE[Generate Nomor Antrian - Go Service]
    GENERATE --> TIKET[Tampilkan Tiket Digital - Vue Modal]
    TIKET --> MENUNGGU[Menunggu Panggilan - Polling API]
    
    MENUNGGU --> API_PANGGIL[GET /api/antrian/status/:nomor]
    API_PANGGIL --> PANGGIL{Petugas Panggil}
    
    PANGGIL --> PETUGAS_LOGIN[Petugas Login - JWT Auth]
    PETUGAS_LOGIN --> API_DASHBOARD[GET /api/petugas/dashboard]
    API_DASHBOARD --> DIPANGGIL[Status: called]
    DIPANGGIL --> INPUT_DOKUMEN[Petugas Input Dokumen - Vue Form]
    INPUT_DOKUMEN --> UPLOAD_BERKAS[Upload Scan Berkas - Multipart]
    UPLOAD_BERKAS --> API_SELESAI[POST /api/antrian/selesai]
    API_SELESAI --> SELESAI[Status: done]
    SELESAI --> UPDATE_KUOTA[Update Kuota Terisi - PostgreSQL]
    UPDATE_KUOTA --> END([Selesai])
```

### 3.2 Skenario Pengguna

#### 3.2.1 Skenario Calon Siswa

| **Langkah** | **Aksi** | **API Call** | **Respons** |
|---|---|---|---|
| 1 | Buka halaman utama | `GET /api/kompetensi` | Daftar KK + kuota |
| 2 | Klik kompetensi | `GET /api/kompetensi/:kode` | Detail KK |
| 3 | Isi nama & NISN | - | Validasi frontend |
| 4 | Submit ambil antrian | `POST /api/antrian/ambil` | Nomor antrian |
| 5 | Cek status berkala | `GET /api/antrian/status/:nomor` | Status & posisi |

#### 3.2.2 Skenario Petugas Loket

| **Langkah** | **Aksi** | **API Call** | **Respons** |
|---|---|---|---|
| 1 | Login | `POST /api/auth/login` | JWT Token |
| 2 | Dashboard | `GET /api/petugas/dashboard` | Waiting list, stats |
| 3 | Panggil berikutnya | `POST /api/antrian/panggil` | Updated status |
| 4 | Input data | `GET /api/antrian/:id` | Data pendaftar |
| 5 | Upload & simpan | `POST /api/antrian/selesai` | Status done |

#### 3.2.3 Skenario Admin

| **Langkah** | **Aksi** | **API Call** | **Respons** |
|---|---|---|---|
| 1 | Login admin | `POST /api/auth/login` | JWT Token (role admin) |
| 2 | CRUD kompetensi | `GET/POST/PUT/DELETE /api/admin/kompetensi` | Data terupdate |
| 3 | Lihat laporan | `GET /api/admin/laporan` | Data agregasi |
| 4 | Export data | `GET /api/admin/laporan/export` | File CSV |

---

## 4. Fitur Fungsional (Core Features)

### 4.1 Manajemen Kompetensi Keahlian (CRUD)

| **ID Fitur** | F-01 |
|---|---|
| **Nama** | Manajemen Kompetensi Keahlian |
| **Deskripsi** | Admin dapat menambah, mengedit, menghapus kompetensi keahlian |
| **Endpoint API** | `GET /api/admin/kompetensi`<br>`POST /api/admin/kompetensi`<br>`PUT /api/admin/kompetensi/:id`<br>`DELETE /api/admin/kompetensi/:id` |
| **Input** | Kode, Nama, Kuota, Loket, Warna |
| **Output** | JSON response dengan data tersimpan |
| **Validasi** | Kode unik, Kuota ≥ 0, Loket tidak boleh kosong |
| **Akses** | Admin only (JWT + role check) |

### 4.2 Ambil Antrian (Public)

| **ID Fitur** | F-02 |
|---|---|
| **Nama** | Ambil Antrian Publik |
| **Deskripsi** | Calon siswa mengisi data minimal dan mendapatkan nomor antrian |
| **Endpoint API** | `POST /api/antrian/ambil` |
| **Request Body** | `{ kompetensi_id, nama_lengkap, nisn, asal_sekolah, no_wa }` |
| **Response** | `{ success, nomor_antrian, id, antrian_ke }` |
| **Validasi** | NISN unik, NISN 10 digit, Kuota belum penuh |
| **Akses** | Publik |

### 4.3 Dashboard Petugas Loket

| **ID Fitur** | F-03 |
|---|---|
| **Nama** | Dashboard Petugas Loket |
| **Deskripsi** | Petugas melihat daftar antrian waiting, memanggil, dan menginput data |
| **Endpoint API** | `GET /api/petugas/dashboard` |
| **Response** | `{ kompetensi, stats, waiting_list, current_called }` |
| **Akses** | Petugas Loket, Admin (JWT required) |

### 4.4 Input Data Dokumen

| **ID Fitur** | F-04 |
|---|---|
| **Nama** | Input Data Dokumen Pendaftar |
| **Deskripsi** | Petugas menginput data lengkap pendaftar dan memverifikasi berkas |
| **Endpoint API** | `GET /api/antrian/:id`<br>`POST /api/antrian/selesai` (multipart/form-data) |
| **Input** | Data diri + checklist berkas + file upload (PDF/Image) |
| **Validasi** | File max 2MB, format PDF/JPG/PNG |
| **Akses** | Petugas Loket |

### 4.5 Monitor Layar TV (Real-time)

| **ID Fitur** | F-05 |
|---|---|
| **Nama** | Monitor Antrian (Big Screen) |
| **Deskripsi** | Tampilan fullscreen dengan auto-refresh setiap 5 detik |
| **Endpoint API** | `GET /api/monitor` (WebSocket atau Polling) |
| **Komponen** | Setiap KK: nomor dipanggil, 2 antrian berikutnya, sisa kuota |
| **Teknologi** | Vue.js dengan interval polling atau WebSocket |
| **Akses** | Publik |

### 4.6 Laporan & Ekspor

| **ID Fitur** | F-06 |
|---|---|
| **Nama** | Laporan Rekap PPDB |
| **Endpoint API** | `GET /api/admin/laporan?tanggal=&kompetensi_id=`<br>`GET /api/admin/laporan/export` |
| **Filter** | Per tanggal, per kompetensi keahlian |
| **Output** | JSON (frontend) + CSV download |
| **Akses** | Admin |

### 4.7 Reset Harian (Cron Job)

| **ID Fitur** | F-07 |
|---|---|
| **Nama** | Reset & Arsipasi Harian |
| **Deskripsi** | Setiap pukul 00:00, data antrian dipindahkan ke tabel histori |
| **Proses** | 1. Copy data `antrian` ke `histori_antrian`<br>2. Delete data `antrian` dengan status done/skip<br>3. Reset `counter_terakhir` ke 0<br>4. Log ke `log_aktivitas` |
| **Eksekusi** | Cron job / Go scheduler (gocron) |

### 4.8 Autentikasi JWT

| **ID Fitur** | F-08 |
|---|---|
| **Nama** | Login Multi-role dengan JWT |
| **Endpoint API** | `POST /api/auth/login`<br>`POST /api/auth/logout`<br>`GET /api/auth/me` |
| **Request** | `{ username, password }` |
| **Response** | `{ token, user }` |
| **Role** | `admin`, `petugas_loket` |
| **Keamanan** | Password hash bcrypt, JWT expiration 24 jam |

### 4.9 Pengecekan Status Antrian (Public)

| **ID Fitur** | F-09 |
|---|---|
| **Nama** | Cek Status Antrian |
| **Endpoint API** | `GET /api/antrian/status/nomor/:nomor`<br>`GET /api/antrian/status/nisn/:nisn` |
| **Response** | `{ nomor_antrian, status, antrian_sebelum, loket, perkiraan_waktu }` |
| **Akses** | Publik |

---

## 5. Struktur Database Final (PostgreSQL)

### 5.1 Entity Relationship Diagram (ERD)

```
┌─────────────────────┐     ┌─────────────────────┐     ┌─────────────────────┐
│  kompetensi_keahlian│     │      antrian        │     │       users         │
├─────────────────────┤     ├─────────────────────┤     ├─────────────────────┤
│ id (PK) BIGSERIAL   │◄────│ kompetensi_id (FK)  │     │ id (PK) BIGSERIAL   │
│ kode VARCHAR(5) UNIQ│     │ id (PK) BIGSERIAL   │     │ username VARCHAR(50)│
│ nama VARCHAR(100)   │     │ nomor_antrian UNIQ  │     │ password_hash TEXT  │
│ kuota INT           │     │ nomor_urut INT      │     │ nama_lengkap VARCHAR│
│ terisi INT DEFAULT 0│     │ nama_lengkap        │     │ role VARCHAR(20)    │
│ loket VARCHAR(10)   │     │ nisn VARCHAR(20)    │────►│ kompetensi_id (FK)  │
│ warna VARCHAR(7)    │     │ asal_sekolah        │     │ last_login TIMESTAMP│
│ counter_terakhir INT│     │ no_wa VARCHAR(15)   │     │ created_at TIMESTAMP│
│ is_active BOOLEAN   │     │ tempat_lahir        │     └─────────────────────┘
│ created_at TIMESTAMP│     │ tanggal_lahir DATE  │
└─────────────────────┘     │ jenis_kelamin CHAR(1)│
                            │ alamat TEXT          │     ┌─────────────────────┐
                            │ nama_ortu VARCHAR(100)│     │   histori_antrian   │
                            │ pekerjaan_ortu VARCHAR│     ├─────────────────────┤
                            │ berkas_ijazah BOOLEAN │     │ (sama dengan        │
                            │ berkas_kk BOOLEAN     │     │  antrian +           │
                            │ berkas_akta BOOLEAN   │     │  tgl_arsip DATE)     │
                            │ berkas_kip BOOLEAN    │     └─────────────────────┘
                            │ berkas_foto BOOLEAN   │
                            │ file_ijazah TEXT      │     ┌─────────────────────┐
                            │ file_kk TEXT          │     │   log_aktivitas     │
                            │ status VARCHAR(20)    │     ├─────────────────────┤
                            │ waktu_ambil TIMESTAMP │     │ id (PK) BIGSERIAL   │
                            │ waktu_dipanggil       │     │ user_id (FK)        │
                            │ waktu_selesai         │     │ action VARCHAR(50)  │
                            └─────────────────────┘     │ detail TEXT         │
                                                        │ ip_address INET      │
                                                        │ created_at TIMESTAMP │
                                                        └─────────────────────┘
```

### 5.2 SQL DDL Final (PostgreSQL)

```sql
-- ------------------------------------------------------------
-- 1. Tabel kompetensi_keahlian
-- ------------------------------------------------------------
CREATE TABLE kompetensi_keahlian (
    id BIGSERIAL PRIMARY KEY,
    kode VARCHAR(5) NOT NULL UNIQUE,
    nama VARCHAR(100) NOT NULL,
    kuota INTEGER DEFAULT 36,
    terisi INTEGER DEFAULT 0,
    loket VARCHAR(10) NOT NULL,
    warna VARCHAR(7) DEFAULT '#3b82f6',
    counter_terakhir INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_kompetensi_kode ON kompetensi_keahlian(kode);
CREATE INDEX idx_kompetensi_active ON kompetensi_keahlian(is_active);

-- ------------------------------------------------------------
-- 2. Tabel antrian
-- ------------------------------------------------------------
CREATE TABLE antrian (
    id BIGSERIAL PRIMARY KEY,
    kompetensi_id BIGINT NOT NULL REFERENCES kompetensi_keahlian(id) ON DELETE CASCADE,
    nomor_antrian VARCHAR(30) NOT NULL UNIQUE,
    nomor_urut INTEGER NOT NULL,
    
    -- Data minimal (dari ambil antrian)
    nama_lengkap VARCHAR(100) NOT NULL,
    nisn VARCHAR(20) NOT NULL UNIQUE,
    asal_sekolah VARCHAR(100),
    no_wa VARCHAR(15),
    
    -- Data tambahan (diisi petugas)
    tempat_lahir VARCHAR(50),
    tanggal_lahir DATE,
    jenis_kelamin CHAR(1) CHECK (jenis_kelamin IN ('L', 'P')),
    alamat TEXT,
    nama_ortu VARCHAR(100),
    pekerjaan_ortu VARCHAR(50),
    
    -- Verifikasi berkas (boolean)
    berkas_ijazah BOOLEAN DEFAULT FALSE,
    berkas_kk BOOLEAN DEFAULT FALSE,
    berkas_akta BOOLEAN DEFAULT FALSE,
    berkas_kip BOOLEAN DEFAULT FALSE,
    berkas_foto BOOLEAN DEFAULT FALSE,
    
    -- Upload file
    file_ijazah TEXT,
    file_kk TEXT,
    
    -- Status antrian
    status VARCHAR(20) DEFAULT 'waiting' CHECK (status IN ('waiting', 'called', 'processing', 'done', 'skip')),
    
    -- Timestamp
    waktu_ambil TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    waktu_dipanggil TIMESTAMP,
    waktu_selesai TIMESTAMP,
    
    -- Audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_antrian_status_kompetensi ON antrian(status, kompetensi_id);
CREATE INDEX idx_antrian_nisn ON antrian(nisn);
CREATE INDEX idx_antrian_nomor ON antrian(nomor_antrian);
CREATE INDEX idx_antrian_waktu_ambil ON antrian(waktu_ambil);

-- ------------------------------------------------------------
-- 3. Tabel histori_antrian (arsip)
-- ------------------------------------------------------------
CREATE TABLE histori_antrian (
    LIKE antrian INCLUDING ALL,
    tgl_arsip DATE DEFAULT CURRENT_DATE
);

CREATE INDEX idx_histori_tgl_arsip ON histori_antrian(tgl_arsip);
CREATE INDEX idx_histori_kompetensi ON histori_antrian(kompetensi_id);

-- ------------------------------------------------------------
-- 4. Tabel users
-- ------------------------------------------------------------
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    nama_lengkap VARCHAR(100),
    role VARCHAR(20) DEFAULT 'petugas_loket' CHECK (role IN ('admin', 'petugas_loket')),
    kompetensi_id BIGINT REFERENCES kompetensi_keahlian(id) ON DELETE SET NULL,
    last_login TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_role ON users(role);

-- ------------------------------------------------------------
-- 5. Tabel log_aktivitas
-- ------------------------------------------------------------
CREATE TABLE log_aktivitas (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    action VARCHAR(50) NOT NULL,
    detail TEXT,
    ip_address INET,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_log_user ON log_aktivitas(user_id);
CREATE INDEX idx_log_created_at ON log_aktivitas(created_at);

-- ------------------------------------------------------------
-- 6. Insert Data Default
-- ------------------------------------------------------------
INSERT INTO kompetensi_keahlian (kode, nama, kuota, loket, warna) VALUES
('TKJ', 'Teknik Komputer Jaringan', 72, 'A1', '#3b82f6'),
('RPL', 'Rekayasa Perangkat Lunak', 72, 'A2', '#ef4444'),
('MM', 'Multimedia', 36, 'B1', '#10b981'),
('TBSM', 'Teknik Sepeda Motor', 72, 'B2', '#f59e0b'),
('AKL', 'Akuntansi', 36, 'C1', '#8b5cf6'),
('OTKP', 'Otomatisasi Perkantoran', 36, 'C2', '#ec4898');

-- Default admin (password: admin123) - bcrypt hash
INSERT INTO users (username, password_hash, nama_lengkap, role) VALUES
('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Administrator', 'admin');

-- Default petugas per kompetensi (password: password123)
INSERT INTO users (username, password_hash, nama_lengkap, role, kompetensi_id) VALUES
('petugas_tkj', '$2a$10$r0.5Z7q3Z9qLqZqLqZqLquZqLqZqLqZqLqZqLqZqLqZqLqZqLqZqL', 'Petugas TKJ', 'petugas_loket', 1),
('petugas_rpl', '$2a$10$r0.5Z7q3Z9qLqZqLqZqLquZqLqZqLqZqLqZqLqZqLqZqLqZqLqZqL', 'Petugas RPL', 'petugas_loket', 2),
('petugas_mm', '$2a$10$r0.5Z7q3Z9qLqZqLqZqLquZqLqZqLqZqLqZqLqZqLqZqLqZqLqZqL', 'Petugas MM', 'petugas_loket', 3);

-- ------------------------------------------------------------
-- 7. Function untuk update updated_at
-- ------------------------------------------------------------
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_kompetensi_updated_at 
    BEFORE UPDATE ON kompetensi_keahlian 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_antrian_updated_at 
    BEFORE UPDATE ON antrian 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ------------------------------------------------------------
-- 8. Function untuk auto increment terisi (optional)
-- ------------------------------------------------------------
CREATE OR REPLACE FUNCTION update_terisi_on_status_change()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'done' AND OLD.status != 'done' THEN
        UPDATE kompetensi_keahlian 
        SET terisi = terisi + 1 
        WHERE id = NEW.kompetensi_id;
    ELSIF OLD.status = 'done' AND NEW.status != 'done' THEN
        UPDATE kompetensi_keahlian 
        SET terisi = terisi - 1 
        WHERE id = NEW.kompetensi_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_terisi
    AFTER UPDATE ON antrian
    FOR EACH ROW
    EXECUTE FUNCTION update_terisi_on_status_change();
```

---

## 6. Implementasi Backend (Go)

### 6.1 Struktur Proyek Go

```
ppdb-smk-backend/
│
├── cmd/
│   └── api/
│       └── main.go                    # Entry point
│
├── internal/
│   ├── config/
│   │   └── config.go                  # Konfigurasi (env, db)
│   │
│   ├── database/
│   │   ├── postgres.go                # Koneksi PostgreSQL
│   │   └── migrations/                # Migration files
│   │
│   ├── models/
│   │   ├── kompetensi.go              # KompetensiKeahlian model
│   │   ├── antrian.go                 # Antrian model
│   │   ├── user.go                    # User model
│   │   └── request.go                 # Request/Response DTO
│   │
│   ├── repository/
│   │   ├── kompetensi_repo.go
│   │   ├── antrian_repo.go
│   │   └── user_repo.go
│   │
│   ├── service/
│   │   ├── auth_service.go
│   │   ├── antrian_service.go
│   │   ├── kompetensi_service.go
│   │   └── laporan_service.go
│   │
│   ├── handler/
│   │   ├── auth_handler.go
│   │   ├── antrian_handler.go
│   │   ├── kompetensi_handler.go
│   │   ├── petugas_handler.go
│   │   ├── monitor_handler.go
│   │   └── laporan_handler.go
│   │
│   ├── middleware/
│   │   ├── auth.go                     # JWT middleware
│   │   ├── cors.go
│   │   └── logger.go
│   │
│   ├── utils/
│   │   ├── jwt.go                      # JWT helper
│   │   ├── password.go                 # Bcrypt helper
│   │   ├── response.go                 # JSON response
│   │   └── upload.go                   # File upload helper
│   │
│   └── router/
│       └── router.go                   # Route definitions
│
├── uploads/                            # Uploaded files
│   ├── ijazah/
│   └── kk/
│
├── .env                                # Environment variables
├── go.mod
├── go.sum
└── Makefile
```

### 6.2 File Konfigurasi (.env)

```env
# Server
SERVER_PORT=8080
SERVER_MODE=release

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=ppdb_smk
DB_SSL_MODE=disable

# JWT
JWT_SECRET=your-super-secret-key-change-this
JWT_EXPIRE_HOURS=24

# Upload
UPLOAD_MAX_SIZE=2097152
UPLOAD_ALLOWED_EXTENSIONS=pdf,jpg,jpeg,png

# School Info
SCHOOL_NAME=SMK Negeri 1
SCHOOL_ADDRESS=Jl. Pendidikan No. 123
SCHOOL_YEAR=2026/2027
```

### 6.3 Main Entry Point (cmd/api/main.go)

```go
package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"ppdb-smk-backend/internal/config"
	"ppdb-smk-backend/internal/database"
	"ppdb-smk-backend/internal/router"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load config
	cfg := config.Load()

	// Connect to database
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close(db)

	// Auto migrate (development only)
	if cfg.ServerMode == "development" {
		database.AutoMigrate(db)
	}

	// Setup router
	r := router.SetupRouter(db, cfg)

	// Start server
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
```

### 6.4 Model Definitions (internal/models/)

**internal/models/kompetensi.go**
```go
package models

import "time"

type KompetensiKeahlian struct {
	ID              int64     `json:"id" gorm:"primaryKey"`
	Kode            string    `json:"kode" gorm:"unique;size:5;not null"`
	Nama            string    `json:"nama" gorm:"size:100;not null"`
	Kuota           int       `json:"kuota" gorm:"default:36"`
	Terisi          int       `json:"terisi" gorm:"default:0"`
	Loket           string    `json:"loket" gorm:"size:10;not null"`
	Warna           string    `json:"warna" gorm:"size:7;default:#3b82f6"`
	CounterTerakhir int       `json:"counter_terakhir" gorm:"default:0"`
	IsActive        bool      `json:"is_active" gorm:"default:true"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type KompetensiResponse struct {
	ID     int64  `json:"id"`
	Kode   string `json:"kode"`
	Nama   string `json:"nama"`
	Kuota  int    `json:"kuota"`
	Terisi int    `json:"terisi"`
	Sisa   int    `json:"sisa"`
	Loket  string `json:"loket"`
	Warna  string `json:"warna"`
	IsFull bool   `json:"is_full"`
}
```

**internal/models/antrian.go**
```go
package models

import (
	"time"
)

type Antrian struct {
	ID             int64      `json:"id" gorm:"primaryKey"`
	KompetensiID   int64      `json:"kompetensi_id" gorm:"not null"`
	NomorAntrian   string     `json:"nomor_antrian" gorm:"unique;size:30;not null"`
	NomorUrut      int        `json:"nomor_urut" gorm:"not null"`
	
	// Data minimal
	NamaLengkap    string     `json:"nama_lengkap" gorm:"size:100;not null"`
	Nisn           string     `json:"nisn" gorm:"unique;size:20;not null"`
	AsalSekolah    string     `json:"asal_sekolah" gorm:"size:100"`
	NoWa           string     `json:"no_wa" gorm:"size:15"`
	
	// Data tambahan
	TempatLahir    string     `json:"tempat_lahir" gorm:"size:50"`
	TanggalLahir   *time.Time `json:"tanggal_lahir"`
	JenisKelamin   string     `json:"jenis_kelamin" gorm:"type:char(1)"`
	Alamat         string     `json:"alamat" gorm:"type:text"`
	NamaOrtu       string     `json:"nama_ortu" gorm:"size:100"`
	PekerjaanOrtu  string     `json:"pekerjaan_ortu" gorm:"size:50"`
	
	// Verifikasi berkas
	BerkasIjazah   bool       `json:"berkas_ijazah" gorm:"default:false"`
	BerkasKk       bool       `json:"berkas_kk" gorm:"default:false"`
	BerkasAkta     bool       `json:"berkas_akta" gorm:"default:false"`
	BerkasKip      bool       `json:"berkas_kip" gorm:"default:false"`
	BerkasFoto     bool       `json:"berkas_foto" gorm:"default:false"`
	
	// File upload
	FileIjazah     string     `json:"file_ijazah" gorm:"type:text"`
	FileKk         string     `json:"file_kk" gorm:"type:text"`
	
	// Status
	Status         string     `json:"status" gorm:"size:20;default:waiting"`
	
	// Timestamp
	WaktuAmbil     time.Time  `json:"waktu_ambil" gorm:"default:CURRENT_TIMESTAMP"`
	WaktuDipanggil *time.Time `json:"waktu_dipanggil"`
	WaktuSelesai   *time.Time `json:"waktu_selesai"`
	
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	
	// Relations
	Kompetensi     KompetensiKeahlian `json:"kompetensi,omitempty" gorm:"foreignKey:KompetensiID"`
}

type AmbilAntrianRequest struct {
	KompetensiID  int64  `json:"kompetensi_id" binding:"required"`
	NamaLengkap   string `json:"nama_lengkap" binding:"required,min=3"`
	Nisn          string `json:"nisn" binding:"required,len=10,numeric"`
	AsalSekolah   string `json:"asal_sekolah"`
	NoWa          string `json:"no_wa"`
}

type StatusAntrianResponse struct {
	NomorAntrian    string `json:"nomor_antrian"`
	Kompetensi      string `json:"kompetensi"`
	Loket           string `json:"loket"`
	Status          string `json:"status"`
	StatusText      string `json:"status_text"`
	AntrianSebelum  int    `json:"antrian_sebelum"`
	PerkiraanWaktu  string `json:"perkiraan_waktu"`
}
```

### 6.5 Repository Layer (internal/repository/)

**internal/repository/antrian_repo.go**
```go
package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"ppdb-smk-backend/internal/models"
)

type AntrianRepository struct {
	db *gorm.DB
}

func NewAntrianRepository(db *gorm.DB) *AntrianRepository {
	return &AntrianRepository{db: db}
}

func (r *AntrianRepository) Create(antrian *models.Antrian) error {
	return r.db.Create(antrian).Error
}

func (r *AntrianRepository) GetByID(id int64) (*models.Antrian, error) {
	var antrian models.Antrian
	err := r.db.Preload("Kompetensi").First(&antrian, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &antrian, err
}

func (r *AntrianRepository) GetByNomorAntrian(nomor string) (*models.Antrian, error) {
	var antrian models.Antrian
	err := r.db.Preload("Kompetensi").Where("nomor_antrian = ?", nomor).First(&antrian).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &antrian, err
}

func (r *AntrianRepository) GetByNisn(nisn string) (*models.Antrian, error) {
	var antrian models.Antrian
	err := r.db.Preload("Kompetensi").Where("nisn = ?", nisn).First(&antrian).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &antrian, err
}

func (r *AntrianRepository) CheckNisnExists(nisn string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Antrian{}).Where("nisn = ? AND status != ?", nisn, "skip").Count(&count).Error
	return count > 0, err
}

func (r *AntrianRepository) GetWaitingList(kompetensiID int64, limit int) ([]models.Antrian, error) {
	var list []models.Antrian
	err := r.db.Where("kompetensi_id = ? AND status = ?", kompetensiID, "waiting").
		Order("waktu_ambil ASC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *AntrianRepository) GetNextWaiting(kompetensiID int64) (*models.Antrian, error) {
	var antrian models.Antrian
	err := r.db.Where("kompetensi_id = ? AND status = ?", kompetensiID, "waiting").
		Order("waktu_ambil ASC").
		First(&antrian).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &antrian, err
}

func (r *AntrianRepository) GetCurrentCalled(kompetensiID int64) (*models.Antrian, error) {
	var antrian models.Antrian
	err := r.db.Where("kompetensi_id = ? AND status = ?", kompetensiID, "called").
		First(&antrian).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &antrian, err
}

func (r *AntrianRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&models.Antrian{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status": status,
	}).Error
}

func (r *AntrianRepository) Panggil(id int64, waktuDipanggil time.Time) error {
	return r.db.Model(&models.Antrian{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":          "called",
		"waktu_dipanggil": waktuDipanggil,
	}).Error
}

func (r *AntrianRepository) Selesaikan(id int64, data map[string]interface{}, waktuSelesai time.Time) error {
	data["status"] = "done"
	data["waktu_selesai"] = waktuSelesai
	return r.db.Model(&models.Antrian{}).Where("id = ?", id).Updates(data).Error
}

func (r *AntrianRepository) GetStats(kompetensiID int64) (map[string]int, error) {
	var stats struct {
		Waiting    int64
		Called     int64
		Processing int64
		Done       int64
		Skip       int64
	}
	
	err := r.db.Model(&models.Antrian{}).
		Select(`
			COUNT(CASE WHEN status = 'waiting' THEN 1 END) as waiting,
			COUNT(CASE WHEN status = 'called' THEN 1 END) as called,
			COUNT(CASE WHEN status = 'processing' THEN 1 END) as processing,
			COUNT(CASE WHEN status = 'done' THEN 1 END) as done,
			COUNT(CASE WHEN status = 'skip' THEN 1 END) as skip
		`).
		Where("kompetensi_id = ?", kompetensiID).
		Scan(&stats).Error
	
	return map[string]int{
		"waiting":    int(stats.Waiting),
		"called":     int(stats.Called),
		"processing": int(stats.Processing),
		"done":       int(stats.Done),
		"skip":       int(stats.Skip),
	}, err
}

func (r *AntrianRepository) CountWaitingBefore(kompetensiID int64, antrianID int64) (int64, error) {
	var count int64
	err := r.db.Model(&models.Antrian{}).
		Where("kompetensi_id = ? AND status = ? AND id < ?", kompetensiID, "waiting", antrianID).
		Count(&count).Error
	return count, err
}
```

### 6.6 Service Layer (internal/service/)

**internal/service/antrian_service.go**
```go
package service

import (
	"fmt"
	"time"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/repository"
	"ppdb-smk-backend/internal/utils"
)

type AntrianService struct {
	antrianRepo     *repository.AntrianRepository
	kompetensiRepo  *repository.KompetensiRepository
	logRepo         *repository.LogRepository
}

func NewAntrianService(
	antrianRepo *repository.AntrianRepository,
	kompetensiRepo *repository.KompetensiRepository,
	logRepo *repository.LogRepository,
) *AntrianService {
	return &AntrianService{
		antrianRepo:    antrianRepo,
		kompetensiRepo: kompetensiRepo,
		logRepo:        logRepo,
	}
}

func (s *AntrianService) AmbilAntrian(req *models.AmbilAntrianRequest) (*models.Antrian, error) {
	// 1. Cek NISN duplikat
	exists, err := s.antrianRepo.CheckNisnExists(req.Nisn)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, utils.ErrDuplicateNISN
	}
	
	// 2. Get kompetensi
	kompetensi, err := s.kompetensiRepo.GetByID(req.KompetensiID)
	if err != nil {
		return nil, err
	}
	if kompetensi == nil {
		return nil, utils.ErrKompetensiNotFound
	}
	
	// 3. Cek kuota
	if kompetensi.Terisi >= kompetensi.Kuota {
		return nil, utils.ErrQuotaFull
	}
	
	// 4. Start transaction
	tx := s.antrianRepo.BeginTx()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 5. Increment counter
	counter, err := s.kompetensiRepo.IncrementCounter(tx, kompetensi.ID)
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	
	// 6. Generate nomor antrian
	nomorAntrian := s.generateNomorAntrian(kompetensi.Kode, counter)
	
	// 7. Create antrian
	antrian := &models.Antrian{
		KompetensiID:  kompetensi.ID,
		NomorAntrian:  nomorAntrian,
		NomorUrut:     counter,
		NamaLengkap:   req.NamaLengkap,
		Nisn:          req.Nisn,
		AsalSekolah:   req.AsalSekolah,
		NoWa:          req.NoWa,
		Status:        "waiting",
		WaktuAmbil:    time.Now(),
	}
	
	if err := s.antrianRepo.CreateWithTx(tx, antrian); err != nil {
		tx.Rollback()
		return nil, err
	}
	
	// 8. Commit
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	
	return antrian, nil
}

func (s *AntrianService) generateNomorAntrian(kode string, counter int) string {
	return fmt.Sprintf("%s-%s-%04d", kode, time.Now().Format("060102"), counter)
}

func (s *AntrianService) GetStatusByNomor(nomor string) (*models.StatusAntrianResponse, error) {
	antrian, err := s.antrianRepo.GetByNomorAntrian(nomor)
	if err != nil {
		return nil, err
	}
	if antrian == nil {
		return nil, utils.ErrAntrianNotFound
	}
	
	// Hitung antrian sebelumnya
	waitingBefore, _ := s.antrianRepo.CountWaitingBefore(antrian.KompetensiID, antrian.ID)
	
	// Estimasi waktu (asumsi 3 menit per antrian)
	estimasiMenit := waitingBefore * 3
	perkiraanWaktu := ""
	if estimasiMenit > 0 {
		perkiraanWaktu = fmt.Sprintf("Sekitar %d menit lagi", estimasiMenit)
	} else {
		perkiraanWaktu = "Segera dipanggil"
	}
	
	statusText := map[string]string{
		"waiting":    "Menunggu dipanggil",
		"called":     "Sedang dipanggil, silakan menuju loket",
		"processing": "Sedang diproses",
		"done":       "Selesai",
		"skip":       "Dibatalkan",
	}[antrian.Status]
	
	return &models.StatusAntrianResponse{
		NomorAntrian:   antrian.NomorAntrian,
		Kompetensi:     antrian.Kompetensi.Nama,
		Loket:          antrian.Kompetensi.Loket,
		Status:         antrian.Status,
		StatusText:     statusText,
		AntrianSebelum: int(waitingBefore),
		PerkiraanWaktu: perkiraanWaktu,
	}, nil
}

func (s *AntrianService) PanggilBerikutnya(kompetensiID int64, petugasID int64) (*models.Antrian, error) {
	// Get next waiting
	next, err := s.antrianRepo.GetNextWaiting(kompetensiID)
	if err != nil {
		return nil, err
	}
	if next == nil {
		return nil, utils.ErrNoWaitingQueue
	}
	
	// Update status
	if err := s.antrianRepo.Panggil(next.ID, time.Now()); err != nil {
		return nil, err
	}
	
	// Log activity
	s.logRepo.Log(petugasID, "PANGGIL", fmt.Sprintf("Memanggil antrian %s", next.NomorAntrian), "")
	
	return next, nil
}

func (s *AntrianService) Selesaikan(antrianID int64, req *models.SelesaiRequest, petugasID int64) error {
	// Get antrian
	antrian, err := s.antrianRepo.GetByID(antrianID)
	if err != nil {
		return err
	}
	if antrian == nil {
		return utils.ErrAntrianNotFound
	}
	
	// Prepare update data
	data := map[string]interface{}{
		"tempat_lahir":    req.TempatLahir,
		"tanggal_lahir":   req.TanggalLahir,
		"jenis_kelamin":   req.JenisKelamin,
		"alamat":          req.Alamat,
		"nama_ortu":       req.NamaOrtu,
		"pekerjaan_ortu":  req.PekerjaanOrtu,
		"berkas_ijazah":   req.BerkasIjazah,
		"berkas_kk":       req.BerkasKk,
		"berkas_akta":     req.BerkasAkta,
		"berkas_kip":      req.BerkasKip,
		"berkas_foto":     req.BerkasFoto,
		"file_ijazah":     req.FileIjazah,
		"file_kk":         req.FileKk,
	}
	
	// Update status
	if err := s.antrianRepo.Selesaikan(antrianID, data, time.Now()); err != nil {
		return err
	}
	
	// Log activity
	s.logRepo.Log(petugasID, "SELESAI", fmt.Sprintf("Menyelesaikan antrian %s", antrian.NomorAntrian), "")
	
	return nil
}

func (s *AntrianService) GetDashboardData(kompetensiID int64) (map[string]interface{}, error) {
	stats, err := s.antrianRepo.GetStats(kompetensiID)
	if err != nil {
		return nil, err
	}
	
	waitingList, err := s.antrianRepo.GetWaitingList(kompetensiID, 10)
	if err != nil {
		return nil, err
	}
	
	currentCalled, err := s.antrianRepo.GetCurrentCalled(kompetensiID)
	if err != nil {
		return nil, err
	}
	
	kompetensi, err := s.kompetensiRepo.GetByID(kompetensiID)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"stats":          stats,
		"waiting_list":   waitingList,
		"current_called": currentCalled,
		"kompetensi":     kompetensi,
	}, nil
}
```

### 6.7 Handler Layer (internal/handler/)

**internal/handler/antrian_handler.go**
```go
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/service"
	"ppdb-smk-backend/internal/utils"
)

type AntrianHandler struct {
	antrianService *service.AntrianService
}

func NewAntrianHandler(antrianService *service.AntrianService) *AntrianHandler {
	return &AntrianHandler{
		antrianService: antrianService,
	}
}

// POST /api/antrian/ambil
func (h *AntrianHandler) AmbilAntrian(c *gin.Context) {
	var req models.AmbilAntrianRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}
	
	antrian, err := h.antrianService.AmbilAntrian(&req)
	if err != nil {
		if err == utils.ErrDuplicateNISN {
			utils.ErrorResponse(c, http.StatusConflict, "NISN sudah terdaftar", nil)
			return
		}
		if err == utils.ErrQuotaFull {
			utils.ErrorResponse(c, http.StatusConflict, "Kuota kompetensi ini sudah penuh", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil antrian", err.Error())
		return
	}
	
	utils.SuccessResponse(c, http.StatusCreated, "Antrian berhasil diambil", gin.H{
		"id":            antrian.ID,
		"nomor_antrian": antrian.NomorAntrian,
		"kompetensi":    antrian.Kompetensi.Nama,
		"loket":         antrian.Kompetensi.Loket,
		"antrian_ke":    antrian.NomorUrut,
	})
}

// GET /api/antrian/status/nomor/:nomor
func (h *AntrianHandler) GetStatusByNomor(c *gin.Context) {
	nomor := c.Param("nomor")
	
	status, err := h.antrianService.GetStatusByNomor(nomor)
	if err != nil {
		if err == utils.ErrAntrianNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Antrian tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal获取 status", err.Error())
		return
	}
	
	utils.SuccessResponse(c, http.StatusOK, "Success", status)
}

// GET /api/antrian/status/nisn/:nisn
func (h *AntrianHandler) GetStatusByNisn(c *gin.Context) {
	nisn := c.Param("nisn")
	
	antrian, err := h.antrianService.GetByNisn(nisn)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal获取 status", err.Error())
		return
	}
	
	if antrian == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Data tidak ditemukan", nil)
		return
	}
	
	status, _ := h.antrianService.GetStatusByNomor(antrian.NomorAntrian)
	utils.SuccessResponse(c, http.StatusOK, "Success", status)
}

// POST /api/antrian/panggil (Petugas)
func (h *AntrianHandler) PanggilAntrian(c *gin.Context) {
	userID := c.GetInt64("user_id")
	kompetensiID := c.GetInt64("kompetensi_id")
	
	antrian, err := h.antrianService.PanggilBerikutnya(kompetensiID, userID)
	if err != nil {
		if err == utils.ErrNoWaitingQueue {
			utils.ErrorResponse(c, http.StatusNotFound, "Tidak ada antrian yang menunggu", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal memanggil antrian", err.Error())
		return
	}
	
	utils.SuccessResponse(c, http.StatusOK, "Antrian dipanggil", gin.H{
		"id":            antrian.ID,
		"nomor_antrian": antrian.NomorAntrian,
		"nama_lengkap":  antrian.NamaLengkap,
	})
}

// GET /api/petugas/dashboard
func (h *AntrianHandler) DashboardPetugas(c *gin.Context) {
	kompetensiID := c.GetInt64("kompetensi_id")
	
	data, err := h.antrianService.GetDashboardData(kompetensiID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data dashboard", err.Error())
		return
	}
	
	utils.SuccessResponse(c, http.StatusOK, "Success", data)
}

// POST /api/antrian/selesai
func (h *AntrianHandler) SelesaikanAntrian(c *gin.Context) {
	userID := c.GetInt64("user_id")
	
	var req models.SelesaiRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}
	
	// Handle file uploads
	if file, err := c.FormFile("file_ijazah"); err == nil {
		// Save file logic
		filename := utils.SaveUploadedFile(file, "ijazah")
		req.FileIjazah = filename
	}
	
	if file, err := c.FormFile("file_kk"); err == nil {
		filename := utils.SaveUploadedFile(file, "kk")
		req.FileKk = filename
	}
	
	if err := h.antrianService.Selesaikan(req.AntrianID, &req, userID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menyimpan data", err.Error())
		return
	}
	
	utils.SuccessResponse(c, http.StatusOK, "Data berhasil disimpan", nil)
}
```

### 6.8 Middleware Auth (internal/middleware/auth.go)

```go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"ppdb-smk-backend/internal/utils"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token tidak ditemukan", nil)
			c.Abort()
			return
		}
		
		// Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Format token salah", nil)
			c.Abort()
			return
		}
		
		claims, err := utils.ValidateJWT(parts[1], jwtSecret)
		if err != nil {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token tidak valid", err.Error())
			c.Abort()
			return
		}
		
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Set("kompetensi_id", claims.KompetensiID)
		
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "admin" {
			utils.ErrorResponse(c, http.StatusForbidden, "Akses ditolak. Admin only.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

func PetugasOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "petugas_loket" && role != "admin" {
			utils.ErrorResponse(c, http.StatusForbidden, "Akses ditolak. Petugas only.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
```

### 6.9 Router Setup (internal/router/router.go)

```go
package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"ppdb-smk-backend/internal/config"
	"ppdb-smk-backend/internal/handler"
	"ppdb-smk-backend/internal/middleware"
	"ppdb-smk-backend/internal/repository"
	"ppdb-smk-backend/internal/service"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	
	// Middleware global
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	
	// Static files
	r.Static("/uploads", "./uploads")
	
	// Repository
	kompetensiRepo := repository.NewKompetensiRepository(db)
	antrianRepo := repository.NewAntrianRepository(db)
	userRepo := repository.NewUserRepository(db)
	logRepo := repository.NewLogRepository(db)
	
	// Service
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	antrianService := service.NewAntrianService(antrianRepo, kompetensiRepo, logRepo)
	kompetensiService := service.NewKompetensiService(kompetensiRepo, logRepo)
	laporanService := service.NewLaporanService(antrianRepo, kompetensiRepo)
	
	// Handler
	authHandler := handler.NewAuthHandler(authService)
	antrianHandler := handler.NewAntrianHandler(antrianService)
	kompetensiHandler := handler.NewKompetensiHandler(kompetensiService)
	petugasHandler := handler.NewPetugasHandler(antrianService)
	monitorHandler := handler.NewMonitorHandler(antrianService, kompetensiService)
	laporanHandler := handler.NewLaporanHandler(laporanService)
	
	// Public routes
	public := r.Group("/api")
	{
		public.GET("/kompetensi", kompetensiHandler.GetAll)
		public.GET("/kompetensi/:kode", kompetensiHandler.GetByKode)
		
		public.POST("/antrian/ambil", antrianHandler.AmbilAntrian)
		public.GET("/antrian/status/nomor/:nomor", antrianHandler.GetStatusByNomor)
		public.GET("/antrian/status/nisn/:nisn", antrianHandler.GetStatusByNisn)
		
		public.GET("/monitor", monitorHandler.GetMonitorData)
		
		public.POST("/auth/login", authHandler.Login)
	}
	
	// Petugas routes (require login)
	petugas := r.Group("/api")
	petugas.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	petugas.Use(middleware.PetugasOnly())
	{
		petugas.GET("/petugas/dashboard", antrianHandler.DashboardPetugas)
		petugas.POST("/antrian/panggil", antrianHandler.PanggilAntrian)
		petugas.POST("/antrian/panggil-ulang/:id", antrianHandler.PanggilUlang)
		petugas.GET("/antrian/:id", antrianHandler.GetAntrianByID)
		petugas.POST("/antrian/selesai", antrianHandler.SelesaikanAntrian)
		petugas.POST("/antrian/skip/:id", antrianHandler.SkipAntrian)
		petugas.POST("/auth/logout", authHandler.Logout)
	}
	
	// Admin routes
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	admin.Use(middleware.AdminOnly())
	{
		// Kompetensi CRUD
		admin.GET("/kompetensi", kompetensiHandler.GetAllAdmin)
		admin.POST("/kompetensi", kompetensiHandler.Create)
		admin.PUT("/kompetensi/:id", kompetensiHandler.Update)
		admin.DELETE("/kompetensi/:id", kompetensiHandler.Delete)
		
		// Laporan
		admin.GET("/laporan", laporanHandler.GetLaporan)
		admin.GET("/laporan/export", laporanHandler.ExportCSV)
		
		// Reset harian
		admin.POST("/reset", adminHandler.ResetHarian)
		
		// User management
		admin.GET("/users", adminHandler.ListUsers)
		admin.POST("/users", adminHandler.CreateUser)
		admin.PUT("/users/:id", adminHandler.UpdateUser)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)
	}
	
	return r
}
```

---

## 7. Implementasi Frontend (Vue.js)

### 7.1 Struktur Proyek Vue.js

```
ppdb-smk-frontend/
│
├── public/
│   └── index.html
│
├── src/
│   ├── assets/
│   │   ├── css/
│   │   │   └── tailwind.css
│   │   └── images/
│   │
│   ├── components/
│   │   ├── common/
│   │   │   ├── Navbar.vue
│   │   │   ├── Footer.vue
│   │   │   ├── LoadingSpinner.vue
│   │   │   └── AlertMessage.vue
│   │   │
│   │   ├── public/
│   │   │   ├── KompetensiCard.vue
│   │   │   ├── AmbilAntrianForm.vue
│   │   │   ├── TiketModal.vue
│   │   │   └── StatusCek.vue
│   │   │
│   │   ├── petugas/
│   │   │   ├── DashboardStats.vue
│   │   │   ├── WaitingList.vue
│   │   │   ├── CurrentCalled.vue
│   │   │   └── InputDokumenForm.vue
│   │   │
│   │   └── admin/
│   │       ├── KompetensiTable.vue
│   │       ├── KompetensiForm.vue
│   │       └── LaporanChart.vue
│   │
│   ├── views/
│   │   ├── HomeView.vue
│   │   ├── AmbilAntrianView.vue
│   │   ├── CekStatusView.vue
│   │   ├── MonitorView.vue
│   │   ├── LoginView.vue
│   │   ├── PetugasDashboard.vue
│   │   ├── AdminKompetensi.vue
│   │   ├── AdminLaporan.vue
│   │   └── NotFound.vue
│   │
│   ├── router/
│   │   └── index.js
│   │
│   ├── stores/
│   │   ├── authStore.js
│   │   ├── antrianStore.js
│   │   ├── kompetensiStore.js
│   │   └── monitorStore.js
│   │
│   ├── services/
│   │   ├── api.js
│   │   ├── authService.js
│   │   ├── antrianService.js
│   │   ├── kompetensiService.js
│   │   └── laporanService.js
│   │
│   ├── utils/
│   │   ├── formatters.js
│   │   ├── validators.js
│   │   └── constants.js
│   │
│   ├── App.vue
│   └── main.js
│
├── .env
├── .env.production
├── index.html
├── package.json
├── vite.config.js
└── tailwind.config.js
```

### 7.2 File Konfigurasi Vue

**.env (development)**
```env
VITE_API_BASE_URL=http://localhost:8080/api
VITE_WS_URL=ws://localhost:8080/ws
VITE_APP_NAME=PPDB SMK Antrian
```

**vite.config.js**
```javascript
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/uploads': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
```

**src/main.js**
```javascript
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './assets/css/tailwind.css'

// Import plugins
import VueSweetalert2 from 'vue-sweetalert2'
import 'sweetalert2/dist/sweetalert2.min.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(VueSweetalert2)

app.mount('#app')
```

### 7.3 API Service (src/services/api.js)

```javascript
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor for JWT
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// Response interceptor for error handling
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default api
```

### 7.4 Authentication Store (src/stores/authStore.js)

```javascript
import { defineStore } from 'pinia'
import api from '@/services/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: null
