-- Migration: Create farmasi_obat_obat_golongans table
-- Timestamp: 20261217140339

CREATE TABLE IF NOT EXISTS farmasi_obat_obat_golongans (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    created_by  BIGINT,
    updated_by  BIGINT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_farmasi_obat_obat_golongans_deleted_at ON farmasi_obat_obat_golongans(deleted_at);
