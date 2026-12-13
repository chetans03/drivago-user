CREATE TABLE drivago_role (
    id              BIGSERIAL       PRIMARY KEY,
    role_name       VARCHAR(50)     NOT NULL,
    is_deleted      BOOLEAN         NOT NULL DEFAULT FALSE,
    is_deactivated  BOOLEAN         NOT NULL DEFAULT FALSE,
    created_by_id   BIGINT          NULL,
    more_data       JSONB           NULL,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ     NULL
);

CREATE UNIQUE INDEX ux_drivago_role_role_name
    ON drivago_role (role_name);

CREATE INDEX ix_drivago_role_deleted_at
    ON drivago_role (deleted_at);

CREATE TABLE drivago_user (
    id                  BIGSERIAL       PRIMARY KEY,
    first_name          VARCHAR(100)    NOT NULL,
    last_name           VARCHAR(100)    NULL,
    phone               VARCHAR(15)     NOT NULL,
    email               VARCHAR(255)    NULL,
    password            VARCHAR(255)    NOT NULL,
    profile_url         VARCHAR(500)    NULL,

    role_id             BIGINT          NOT NULL,
    profile_completion  INTEGER         NOT NULL DEFAULT 0,
    is_driver_active    BOOLEAN         NOT NULL DEFAULT FALSE,

    created_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ     NULL,

    CONSTRAINT fk_drivago_user_role
        FOREIGN KEY (role_id) REFERENCES drivago_role (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);

CREATE UNIQUE INDEX ux_drivago_user_phone
    ON drivago_user (phone)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX ux_drivago_user_email
    ON drivago_user (email)
    WHERE deleted_at IS NULL AND email IS NOT NULL;

CREATE INDEX ix_drivago_user_role_id
    ON drivago_user (role_id);

CREATE INDEX ix_drivago_user_deleted_at
    ON drivago_user (deleted_at);

CREATE INDEX ix_drivago_user_name
    ON drivago_user (first_name, last_name);

CREATE TABLE drivago_driver (
    id                      BIGSERIAL       PRIMARY KEY,
    user_id                 BIGINT          NOT NULL,
    license_no              VARCHAR(50)     NOT NULL,
    license_expiry          TIMESTAMPTZ     NOT NULL,

    is_available            BOOLEAN         NOT NULL DEFAULT FALSE,
    is_verified             BOOLEAN         NOT NULL DEFAULT FALSE,
    is_profile_completed    BOOLEAN         NOT NULL DEFAULT FALSE,

    avg_rating              NUMERIC(3,2)    NOT NULL DEFAULT 0.00,
    total_trips             INTEGER         NOT NULL DEFAULT 0,

    created_at              TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    deleted_at              TIMESTAMPTZ     NULL,

    CONSTRAINT fk_drivago_driver_user
        FOREIGN KEY (user_id) REFERENCES drivago_user (id)
        ON UPDATE CASCADE
        ON DELETE CASCADE
);

CREATE UNIQUE INDEX ux_drivago_driver_user_id
    ON drivago_driver (user_id)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX ux_drivago_driver_license_no
    ON drivago_driver (license_no)
    WHERE deleted_at IS NULL;

CREATE INDEX ix_drivago_driver_is_available
    ON drivago_driver (is_available)
    WHERE is_available = TRUE AND deleted_at IS NULL;

CREATE INDEX ix_drivago_driver_is_verified
    ON drivago_driver (is_verified)
    WHERE is_verified = FALSE AND deleted_at IS NULL;

CREATE INDEX ix_drivago_driver_deleted_at
    ON drivago_driver (deleted_at);

CREATE INDEX ix_drivago_driver_license_expiry
    ON drivago_driver (license_expiry)
    WHERE deleted_at IS NULL;

ALTER TABLE drivago_role
    ADD CONSTRAINT fk_drivago_role_created_by
        FOREIGN KEY (created_by_id) REFERENCES drivago_user (id)
        ON UPDATE CASCADE
        ON DELETE SET NULL;

INSERT INTO drivago_role (role_name, created_by_id, more_data)
VALUES
    ('user',   NULL, '{"system_generated": true}'::jsonb),
    ('driver', NULL, '{"system_generated": true}'::jsonb),
    ('admin',  NULL, '{"system_generated": true}'::jsonb),
    ('help',   NULL, '{"system_generated": true}'::jsonb)
ON CONFLICT (role_name) DO NOTHING;

CREATE OR REPLACE FUNCTION trg_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_drivago_role_updated_at
    BEFORE UPDATE ON drivago_role
    FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();

CREATE TRIGGER trg_drivago_user_updated_at
    BEFORE UPDATE ON drivago_user
    FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();

CREATE TRIGGER trg_drivago_driver_updated_at
    BEFORE UPDATE ON drivago_driver
    FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();