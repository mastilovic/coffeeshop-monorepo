DROP INDEX IF EXISTS stamp_pass_device_library_idx;
DROP INDEX IF EXISTS stamp_pass_device_serial_idx;
DROP TABLE IF EXISTS stamp_pass_device;

DROP INDEX IF EXISTS stamp_event_shop_created_idx;
DROP TABLE IF EXISTS stamp_event;
DROP INDEX IF EXISTS stamp_card_serial_idx;
DROP INDEX IF EXISTS stamp_card_shop_id_idx;
DROP INDEX IF EXISTS stamp_card_one_open_per_holder_shop;
DROP TABLE IF EXISTS stamp_card;
DROP TABLE IF EXISTS stamp_holder;
DROP TABLE IF EXISTS stamp_program;

DELETE FROM plan_tier_features WHERE feature_key = 'stamp_loyalty';
DELETE FROM feature_catalog WHERE feature_key = 'stamp_loyalty';
