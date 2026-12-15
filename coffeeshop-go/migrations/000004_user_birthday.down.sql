ALTER TABLE users DROP CONSTRAINT IF EXISTS users_birthday_pair_check;
ALTER TABLE users DROP COLUMN IF EXISTS birthday_changed_at;
ALTER TABLE users DROP COLUMN IF EXISTS birthday_year;
ALTER TABLE users DROP COLUMN IF EXISTS birthday_day;
ALTER TABLE users DROP COLUMN IF EXISTS birthday_month;
