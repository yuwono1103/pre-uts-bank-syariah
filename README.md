# Pre-UTS Sistem Terdistribusi — Aplikasi 3-Tier Bank Syariah

Aplikasi manajemen **Rekening Nasabah Bank Syariah** berbasis arsitektur **3-tier** terkontainerisasi penuh dengan bonus *load balancing* **2 replika layanan backend** di belakang Nginx. Studi kasus dan struktur entitas rekening (`nomor_rekening`, `jenis_akad`, `kode_cabang`) diselaraskan dengan proyek Data Engineering (`uts-de-bank-syariah`) agar siap dikembangkan ke arsitektur *microservices* pada tahap UTS.

## Arsitektur 3-Tier
Diagram arsitektur tersedia di [`docs/3-tier-architecture.md`](docs/3-tier-architecture.md).

- **Presentation Tier:** Next.js 14 (`http://localhost:3000`) — antarmuka CRUD Rekening Syariah (Create, Read List & Detail, Update, Delete).
- **Load Balancer (Extra Credit):** Nginx (`http://localhost:8085`) — mendistribusikan trafik secara *round-robin* ke 2 replika backend dan meneruskan `X-Request-ID`.
- **Application Tier:** Go 1.22 REST API (`2 replicas`) — validasi input bisnis syariah, endpoint `GET /healthz`, dan *structured JSON logging* (`log/slog`) dengan `request_id`.
- **Data Tier:** PostgreSQL 16 — menyimpan tabel `rekening` dengan *auto-migration* dari `backend/migrations/001_create_rekening.sql`.

## Cara Menjalankan
1. Salin berkas contoh konfigurasi lingkungan:

       cp .env.example .env

2. Jalankan seluruh layanan dengan satu perintah:

       docker compose up -d --build

3. Pastikan seluruh container aktif dan sehat:

       docker compose ps

4. Akses aplikasi:
   - **Frontend Web:** `http://localhost:3000`
   - **Health Check API (via Nginx):** `http://localhost:8085/healthz`
   - **REST API Endpoint:** `http://localhost:8085/api/rekening`

## Daftar Endpoint API
- `GET /healthz` — memeriksa konektivitas layanan Go ke PostgreSQL dan menampilkan ID replika.
- `GET /api/rekening` — mengambil daftar seluruh rekening syariah.
- `GET /api/rekening/{id}` — mengambil detail satu rekening berdasarkan ID.
- `POST /api/rekening` — membuka rekening syariah baru dengan validasi input.
- `PUT /api/rekening/{id}` — memperbarui data nasabah, akad, cabang, saldo, atau status rekening.
- `DELETE /api/rekening/{id}` — menghapus rekening berdasarkan ID.
