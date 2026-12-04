# Catatan Penggunaan AI (AI-USAGE.md)

- **Alat AI yang digunakan:** Gemini
- **Bagian yang dibantu AI:**
  1. Perancangan struktur repositori 3-tier yang selaras dengan domain Bank Syariah pada proyek Data Engineering (`uts-de-bank-syariah`).
  2. Pembuatan kode REST API Go (`backend/main.go`) termasuk middleware *structured JSON logging* dengan `request_id`, endpoint `/healthz`, dan validasi input domain syariah.
  3. Pembuatan antarmuka CRUD Next.js (`frontend/src/app/page.js`), skema migrasi SQL (`backend/migrations/001_create_rekening.sql`), konfigurasi Nginx *load balancer* (2 replika backend), dan `docker-compose.yml`.
  4. Penyelesaian konflik port host dan DNS internal Docker saat menjalankan stack di WSL2 Ubuntu.
- **Verifikasi dan pengujian mandiri:**
  - Seluruh container di-build dan dijalankan secara lokal menggunakan `docker compose up -d --build`.
  - Seluruh alur CRUD (Create, List, Detail, Update, Delete), validasi error input, distribusi *round-robin* antar 2 replika backend, isi tabel PostgreSQL, serta output JSON logs diverifikasi secara langsung.
