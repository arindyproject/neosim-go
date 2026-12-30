-- Migration: Create farmasi_gudang_mutasis table
-- Timestamp: 20261230152708

CREATE TABLE IF NOT EXISTS farmasi_gudang_mutasis (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    created_by  BIGINT,
    updated_by  BIGINT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_farmasi_gudang_mutasis_deleted_at ON farmasi_gudang_mutasis(deleted_at);
