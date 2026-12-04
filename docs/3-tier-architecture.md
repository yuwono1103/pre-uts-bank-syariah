# Diagram Arsitektur 3-Tier — Bank Syariah

~~~mermaid
flowchart LR
    User([Browser Pengguna]) -->|HTTP :3000| FE[Presentation Tier\nNext.js 14 Frontend]
    FE -->|REST JSON /api/* :8085| NGX[Reverse Proxy / Load Balancer\nNginx :80]
    NGX -->|Round-Robin + X-Request-ID| BE1[Application Tier\nGo REST API Replica 1]
    NGX -->|Round-Robin + X-Request-ID| BE2[Application Tier\nGo REST API Replica 2]
    BE1 -->|SQL TCP :5432| DB[(Data Tier\nPostgreSQL 16 + SQL Migrations)]
    BE2 -->|SQL TCP :5432| DB
~~~

## Pemisahan Tanggung Jawab Tier
1. **Presentation Tier (`frontend`):** Aplikasi web Next.js yang hanya berinteraksi melalui HTTP REST API (`NEXT_PUBLIC_API_URL`) dan tidak terhubung langsung ke database.
2. **Application Tier (`backend` — 2 replika di belakang `nginx`):** Layanan Go yang menegakkan aturan bisnis syariah (validasi nomor rekening 8–20 digit, akad `Wadiah`/`Mudharabah`/`Murabahah`/`Musyarakah`, saldo non-negatif), menyediakan endpoint `GET /healthz`, serta mencatat *structured JSON logs* dengan `request_id`.
3. **Data Tier (`db`):** PostgreSQL 16 terisolasi di jaringan internal Docker (`bank_net`) dengan skema tabel dan data awal yang dijalankan otomatis melalui `backend/migrations/001_create_rekening.sql`.
