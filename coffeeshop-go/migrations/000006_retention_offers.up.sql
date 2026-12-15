CREATE TABLE IF NOT EXISTS retention_campaign (
    id UUID PRIMARY KEY,
    shop_id UUID NOT NULL REFERENCES shop(id) ON DELETE CASCADE,
    message TEXT NOT NULL,
    perk_title VARCHAR(255),
    expires_at TIMESTAMP,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS retention_campaign_shop_idx
    ON retention_campaign (shop_id, created_at DESC);

CREATE TABLE IF NOT EXISTS retention_offer (
    id UUID PRIMARY KEY,
    shop_id UUID NOT NULL REFERENCES shop(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    offer_type VARCHAR(20) NOT NULL CHECK (offer_type IN ('BIRTHDAY', 'CAMPAIGN')),
    status VARCHAR(20) NOT NULL CHECK (status IN ('OPEN', 'REDEEMED', 'EXPIRED')),
    campaign_id UUID REFERENCES retention_campaign(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    expires_at TIMESTAMP,
    birthday_year INTEGER,
    redeemed_at TIMESTAMP,
    redeemed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS retention_offer_birthday_uidx
    ON retention_offer (user_id, shop_id, birthday_year)
    WHERE offer_type = 'BIRTHDAY' AND birthday_year IS NOT NULL;

CREATE INDEX IF NOT EXISTS retention_offer_user_idx
    ON retention_offer (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS retention_offer_shop_status_idx
    ON retention_offer (shop_id, status);
