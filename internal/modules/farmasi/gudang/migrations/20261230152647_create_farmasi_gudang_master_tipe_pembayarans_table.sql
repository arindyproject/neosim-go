-- Migration: Create farmasi_gudang_master_tipe_pembayarans table
-- Timestamp: 20261230152647

CREATE TABLE IF NOT EXISTS farmasi_gudang_master_tipe_pembayarans (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    created_by  BIGINT,
    updated_by  BIGINT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_farmasi_gudang_master_tipe_pembayarans_deleted_at ON farmasi_gudang_master_tipe_pembayarans(deleted_at);
