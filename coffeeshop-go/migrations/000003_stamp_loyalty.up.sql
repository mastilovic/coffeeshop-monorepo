-- Wallet stamp loyalty domain (separate from loyalty_plan tiers).

INSERT INTO feature_catalog (feature_key, display_name, description, monthly_price_cents, limit_type, limit_value, is_selectable_custom, sort_order, is_active)
VALUES
    ('stamp_loyalty', 'Stamp loyalty card', 'Wallet stamp cards, counter stamps, and redemptions', 1500, NULL, NULL, TRUE, 55, TRUE)
ON CONFLICT (feature_key) DO NOTHING;

INSERT INTO plan_tier_features (tier, feature_key, included)
VALUES
    ('STARTER', 'stamp_loyalty', FALSE),
    ('GROWTH', 'stamp_loyalty', TRUE),
    ('PRO', 'stamp_loyalty', TRUE)
ON CONFLICT (tier, feature_key) DO NOTHING;

CREATE TABLE IF NOT EXISTS stamp_program (
    id UUID PRIMARY KEY,
    shop_id UUID NOT NULL UNIQUE REFERENCES shop(id) ON DELETE CASCADE,
    stamps_required INTEGER NOT NULL CHECK (stamps_required >= 2),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stamp_holder (
    id UUID PRIMARY KEY,
    authentication_token VARCHAR(64) NOT NULL UNIQUE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stamp_card (
    id UUID PRIMARY KEY,
    shop_id UUID NOT NULL REFERENCES shop(id) ON DELETE CASCADE,
    stamp_holder_id UUID NOT NULL REFERENCES stamp_holder(id) ON DELETE CASCADE,
    serial VARCHAR(64) NOT NULL UNIQUE,
    stamps_count INTEGER NOT NULL DEFAULT 0,
    stamps_required INTEGER NOT NULL CHECK (stamps_required >= 2),
    status VARCHAR(20) NOT NULL CHECK (status IN ('OPEN', 'REDEEMED')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS stamp_card_one_open_per_holder_shop
    ON stamp_card (stamp_holder_id, shop_id)
    WHERE status = 'OPEN';

CREATE INDEX IF NOT EXISTS stamp_card_shop_id_idx ON stamp_card (shop_id);
CREATE INDEX IF NOT EXISTS stamp_card_serial_idx ON stamp_card (serial);

CREATE TABLE IF NOT EXISTS stamp_event (
    id UUID PRIMARY KEY,
    stamp_card_id UUID NOT NULL REFERENCES stamp_card(id) ON DELETE CASCADE,
    shop_id UUID NOT NULL REFERENCES shop(id) ON DELETE CASCADE,
    event_type VARCHAR(20) NOT NULL CHECK (event_type IN ('STAMP', 'REDEEM')),
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS stamp_event_shop_created_idx ON stamp_event (shop_id, created_at DESC);

CREATE TABLE IF NOT EXISTS stamp_pass_device (
    id UUID PRIMARY KEY,
    device_library_id VARCHAR(128) NOT NULL,
    push_token VARCHAR(512) NOT NULL,
    serial VARCHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS stamp_pass_device_serial_idx ON stamp_pass_device (serial);
CREATE INDEX IF NOT EXISTS stamp_pass_device_library_idx ON stamp_pass_device (device_library_id);
