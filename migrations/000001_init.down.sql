SET search_path TO table_flow, public;

DROP TABLE IF EXISTS queue_daily_stats CASCADE;
DROP TABLE IF EXISTS web_push_subscriptions CASCADE;
DROP TABLE IF EXISTS queue_entries CASCADE;
DROP TABLE IF EXISTS staff_users CASCADE;
DROP TABLE IF EXISTS tables CASCADE;
DROP TABLE IF EXISTS halls CASCADE;
DROP TABLE IF EXISTS restaurants CASCADE;

DROP TYPE IF EXISTS notification_channel;
DROP TYPE IF EXISTS staff_role;
DROP TYPE IF EXISTS queue_status;
DROP TYPE IF EXISTS table_status;

DROP SCHEMA IF EXISTS table_flow CASCADE;

DROP EXTENSION IF EXISTS "uuid-ossp";