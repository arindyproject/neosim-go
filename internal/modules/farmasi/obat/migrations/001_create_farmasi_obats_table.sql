-- Migration: Create farmasi_obats table and supporting indexes/pivot
-- Timestamp: 20261217140318

CREATE TABLE IF NOT EXISTS farmasi_obats (
    id               BIGSERIAL      PRIMARY KEY,
    code             VARCHAR(64),
    kfa_code         VARCHAR(64),
    fhir_code        VARCHAR(64),
    bpjs_code        VARCHAR(64),
    barcode          VARCHAR(64),
    name             VARCHAR(255)   NOT NULL,
    keterangan       TEXT,
    psikotropika     BOOLEAN        NOT NULL DEFAULT FALSE,
    support_bpjs     BOOLEAN        NOT NULL DEFAULT FALSE,
    satuan_besar_id  BIGINT         NOT NULL,
    satuan_kecil_id  BIGINT         NOT NULL,
    pack             NUMERIC(12,2)  NOT NULL DEFAULT 0,
    jenis_id         BIGINT         NOT NULL,
    golongan_id      BIGINT         NOT NULL,
    margin           NUMERIC(5,2)   NOT NULL DEFAULT 20.00,
    margin_khusus    NUMERIC(5,2),
    is_aktif         BOOLEAN        NOT NULL DEFAULT TRUE,
    alasan_menghapus TEXT,
    created_by       BIGINT,
    updated_by       BIGINT,
    deleted_by       BIGINT,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

-- Partial unique indexes (menghormati soft delete & mengabaikan NULL)
CREATE UNIQUE INDEX IF NOT EXISTS uq_farmasi_obat_code_active
    ON farmasi_obats (code)
    WHERE code IS NOT NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_farmasi_obat_kfa_code_active
    ON farmasi_obats (kfa_code)
    WHERE kfa_code IS NOT NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_farmasi_obat_barcode_active
    ON farmasi_obats (barcode)
    WHERE barcode IS NOT NULL AND deleted_at IS NULL;

-- Index pendukung filter & lookup
CREATE INDEX IF NOT EXISTS idx_farmasi_obats_deleted_at
    ON farmasi_obats (deleted_at);

CREATE INDEX IF NOT EXISTS idx_farmasi_obats_is_aktif
    ON farmasi_obats (is_aktif);

CREATE INDEX IF NOT EXISTS idx_farmasi_obats_fhir_code
    ON farmasi_obats (fhir_code)
    WHERE fhir_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_farmasi_obats_bpjs_code
    ON farmasi_obats (bpjs_code)
    WHERE bpjs_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_farmasi_obats_margin_khusus
    ON farmasi_obats (margin_khusus)
    WHERE margin_khusus IS NOT NULL;

-- Tabel pivot many-to-many kategori obat
-- Catatan: sesuaikan nama tabel referensi kategori bila berbeda dari farmasi_obat_kategoris
CREATE TABLE IF NOT EXISTS farmasi_obat_obat_kategoris (
    farmasi_obat_id  BIGINT NOT NULL,
    obat_kategori_id BIGINT NOT NULL,
    PRIMARY KEY (farmasi_obat_id, obat_kategori_id),
    CONSTRAINT fk_pivot_farmasi_obat
        FOREIGN KEY (farmasi_obat_id) REFERENCES farmasi_obats (id)
        ON UPDATE CASCADE ON DELETE CASCADE
);