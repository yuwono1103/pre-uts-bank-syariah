CREATE TABLE IF NOT EXISTS rekening (
    id SERIAL PRIMARY KEY,
    nomor_rekening VARCHAR(20) UNIQUE NOT NULL,
    nama_nasabah VARCHAR(100) NOT NULL,
    jenis_akad VARCHAR(30) NOT NULL CHECK (jenis_akad IN ('Wadiah', 'Mudharabah', 'Murabahah', 'Musyarakah')),
    kode_cabang VARCHAR(10) NOT NULL,
    saldo BIGINT NOT NULL DEFAULT 0 CHECK (saldo >= 0),
    status VARCHAR(15) NOT NULL DEFAULT 'AKTIF' CHECK (status IN ('AKTIF', 'NONAKTIF')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO rekening (nomor_rekening, nama_nasabah, jenis_akad, kode_cabang, saldo, status)
VALUES
    ('7001001001', 'Ahmad Fauzan', 'Wadiah', 'CBG-BGR', 5000000, 'AKTIF'),
    ('7001001002', 'Siti Aminah', 'Mudharabah', 'CBG-JKT', 12500000, 'AKTIF'),
    ('7001001003', 'Budi Santoso', 'Murabahah', 'CBG-BDG', 3250000, 'NONAKTIF')
ON CONFLICT (nomor_rekening) DO NOTHING;
