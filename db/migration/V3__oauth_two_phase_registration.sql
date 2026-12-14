ALTER TABLE drivago_user
    ALTER COLUMN username DROP NOT NULL,
    ADD COLUMN IF NOT EXISTS password VARCHAR(255),
    ADD COLUMN IF NOT EXISTS profile_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS profile_completion INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS is_driver_active BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS profile_completed BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE drivago_user
    ALTER COLUMN password DROP NOT NULL;

UPDATE drivago_user
SET password = NULL
WHERE password = '';

ALTER TABLE drivago_role
    ADD COLUMN IF NOT EXISTS created_by_id BIGINT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_drivago_role_created_by_id
    ON drivago_role (created_by_id);
CREATE INDEX IF NOT EXISTS idx_drivago_user_email_lower
    ON drivago_user (LOWER(email));
CREATE UNIQUE INDEX IF NOT EXISTS idx_drivago_user_phone
    ON drivago_user (phone);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_drivago_user_role'
          AND conrelid = 'drivago_user'::regclass
    ) THEN
        ALTER TABLE drivago_user
            ADD CONSTRAINT fk_drivago_user_role
            FOREIGN KEY (role_id) REFERENCES drivago_role (id)
            ON UPDATE CASCADE ON DELETE RESTRICT
            NOT VALID;
    END IF;
END;
$$;

CREATE TABLE IF NOT EXISTS drivago_driver (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE REFERENCES drivago_user (id) ON UPDATE CASCADE ON DELETE CASCADE,
    license_no VARCHAR(50) NOT NULL UNIQUE,
    license_expiry TIMESTAMPTZ NOT NULL,
    is_available BOOLEAN NOT NULL DEFAULT FALSE,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    is_profile_completed BOOLEAN NOT NULL DEFAULT FALSE,
    avg_rating NUMERIC(3, 2) NOT NULL DEFAULT 0.00,
    total_trips INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_drivago_driver_is_available
    ON drivago_driver (is_available);
CREATE INDEX IF NOT EXISTS idx_drivago_driver_deleted_at
    ON drivago_driver (deleted_at);

CREATE TABLE IF NOT EXISTS user_auth_identities (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES drivago_user (id) ON UPDATE CASCADE ON DELETE CASCADE,
    provider VARCHAR(32) NOT NULL,
    provider_subject VARCHAR(255) NOT NULL,
    email_claim VARCHAR(255),
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_user_auth_identity_provider CHECK (provider IN ('local', 'google')),
    CONSTRAINT idx_provider_subject UNIQUE (provider, provider_subject)
);

CREATE INDEX IF NOT EXISTS idx_user_auth_identities_user_id
    ON user_auth_identities (user_id);
