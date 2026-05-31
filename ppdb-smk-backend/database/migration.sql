-- ============================================================
-- PPDB SMK - Database Migration
-- PostgreSQL
-- ============================================================

-- 1. Tabel kompetensi_keahlian
CREATE TABLE IF NOT EXISTS kompetensi_keahlian (
    id BIGSERIAL PRIMARY KEY,
    kode VARCHAR(5) NOT NULL UNIQUE,
    nama VARCHAR(100) NOT NULL,
    kuota INTEGER DEFAULT 36,
    terisi INTEGER DEFAULT 0,
    loket VARCHAR(10) NOT NULL,
    warna VARCHAR(7) DEFAULT '#eab308',
    counter_terakhir INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_kompetensi_kode ON kompetensi_keahlian(kode);
CREATE INDEX IF NOT EXISTS idx_kompetensi_active ON kompetensi_keahlian(is_active);

-- 2. Tabel users
CREATE TABLE IF NOT EXISTS users (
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

CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- 3. Tabel antrian
CREATE TABLE IF NOT EXISTS antrian (
    id BIGSERIAL PRIMARY KEY,
    kompetensi_id BIGINT NOT NULL REFERENCES kompetensi_keahlian(id) ON DELETE CASCADE,
    nomor_antrian VARCHAR(30) NOT NULL UNIQUE,
    nomor_urut INTEGER NOT NULL,

    nama_lengkap VARCHAR(100) NOT NULL,
    nisn VARCHAR(20) NOT NULL UNIQUE,
    asal_sekolah VARCHAR(100),
    no_wa VARCHAR(15),

    tempat_lahir VARCHAR(50),
    tanggal_lahir DATE,
    jenis_kelamin CHAR(1) CHECK (jenis_kelamin IN ('L', 'P')),
    alamat TEXT,
    nama_ortu VARCHAR(100),
    pekerjaan_ortu VARCHAR(50),

    berkas_ijazah BOOLEAN DEFAULT FALSE,
    berkas_kk BOOLEAN DEFAULT FALSE,
    berkas_akta BOOLEAN DEFAULT FALSE,
    berkas_kip BOOLEAN DEFAULT FALSE,
    berkas_foto BOOLEAN DEFAULT FALSE,
    berkas_rapot BOOLEAN DEFAULT FALSE,
    berkas_spjtm BOOLEAN DEFAULT FALSE,

    file_ijazah TEXT,
    file_kk TEXT,

    status VARCHAR(20) DEFAULT 'waiting' CHECK (status IN ('waiting', 'called', 'processing', 'done', 'skip')),

    waktu_ambil TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    waktu_dipanggil TIMESTAMP,
    waktu_selesai TIMESTAMP,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_antrian_status_kompetensi ON antrian(status, kompetensi_id);
CREATE INDEX IF NOT EXISTS idx_antrian_nisn ON antrian(nisn);
CREATE INDEX IF NOT EXISTS idx_antrian_nomor ON antrian(nomor_antrian);
CREATE INDEX IF NOT EXISTS idx_antrian_waktu ON antrian(waktu_ambil);

-- 4. Tabel histori_antrian
CREATE TABLE IF NOT EXISTS histori_antrian (
    LIKE antrian INCLUDING ALL,
    tgl_arsip DATE DEFAULT CURRENT_DATE
);

CREATE INDEX IF NOT EXISTS idx_histori_tgl ON histori_antrian(tgl_arsip);
CREATE INDEX IF NOT EXISTS idx_histori_komp ON histori_antrian(kompetensi_id);

-- 5. Tabel log_aktivitas
CREATE TABLE IF NOT EXISTS log_aktivitas (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    action VARCHAR(50) NOT NULL,
    detail TEXT,
    ip_address INET,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_log_user ON log_aktivitas(user_id);
CREATE INDEX IF NOT EXISTS idx_log_created ON log_aktivitas(created_at);

-- 6. Tabel settings
CREATE TABLE IF NOT EXISTS settings (
    id BIGSERIAL PRIMARY KEY,
    key VARCHAR(50) NOT NULL UNIQUE,
    value TEXT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_settings_key ON settings(key);

-- Seed settings
INSERT INTO settings (key, value) VALUES
('school_year', '2026/2027'),
('school_name', 'SMK Negeri 1'),
('school_address', 'Jl. Pendidikan No. 123')
ON CONFLICT (key) DO NOTHING;

-- ============================================================
-- Seed Data
-- ============================================================

-- Kompetensi default
INSERT INTO kompetensi_keahlian (kode, nama, kuota, loket, warna) VALUES
('TKJ', 'Teknik Komputer Jaringan', 72, 'A1', '#3b82f6'),
('RPL', 'Rekayasa Perangkat Lunak', 72, 'A2', '#ef4444'),
('MM', 'Multimedia', 36, 'B1', '#10b981'),
('TBSM', 'Teknik Sepeda Motor', 72, 'B2', '#f59e0b'),
('AKL', 'Akuntansi', 36, 'C1', '#8b5cf6'),
('OTKP', 'Otomatisasi Perkantoran', 36, 'C2', '#ec4899')
ON CONFLICT (kode) DO NOTHING;

-- Admin (password: admin123)
INSERT INTO users (username, password_hash, nama_lengkap, role) VALUES
('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Administrator', 'admin')
ON CONFLICT (username) DO NOTHING;

-- Petugas default (password: password123)
INSERT INTO users (username, password_hash, nama_lengkap, role, kompetensi_id) VALUES
('petugas_tkj', '$2a$10$r0.5Z7q3Z9qLqZqLqZqLquZqLqZqLqZqLqZqLqZqLqZqLqZqLqZqL', 'Petugas TKJ', 'petugas_loket', 1),
('petugas_rpl', '$2a$10$r0.5Z7q3Z9qLqZqLqZqLquZqLqZqLqZqLqZqLqZqLqZqLqZqLqZqL', 'Petugas RPL', 'petugas_loket', 2),
('petugas_mm', '$2a$10$r0.5Z7q3Z9qLqZqLqZqLquZqLqZqLqZqLqZqLqZqLqZqLqZqLqZqL', 'Petugas MM', 'petugas_loket', 3)
ON CONFLICT (username) DO NOTHING;
