-- Migration: Create farmasi_obat_obat_jeniss table
-- Timestamp: 20261216114754

CREATE TABLE IF NOT EXISTS farmasi_obat_obat_jeniss (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    created_by  BIGINT,
    updated_by  BIGINT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_farmasi_obat_obat_jeniss_deleted_at ON farmasi_obat_obat_jeniss(deleted_at);
