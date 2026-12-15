-- Optional birthday on Find users. Month and day are a pair; year may be omitted.

ALTER TABLE users ADD COLUMN IF NOT EXISTS birthday_month SMALLINT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS birthday_day SMALLINT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS birthday_year SMALLINT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS birthday_changed_at TIMESTAMP;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_birthday_pair_check;
ALTER TABLE users ADD CONSTRAINT users_birthday_pair_check CHECK (
    (birthday_month IS NULL AND birthday_day IS NULL)
    OR (birthday_month BETWEEN 1 AND 12 AND birthday_day BETWEEN 1 AND 31)
);
