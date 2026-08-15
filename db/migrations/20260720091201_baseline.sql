-- Create "inbound_infos" table
CREATE TABLE `inbound_infos` (
  `id` integer NULL PRIMARY KEY AUTOINCREMENT,
  `tag` text NOT NULL,
  `protocol` text NOT NULL,
  `port` integer NULL DEFAULT 0,
  `settings` blob NULL
);
-- Create index "idx_inbound_infos_tag" to table: "inbound_infos"
CREATE UNIQUE INDEX `idx_inbound_infos_tag` ON `inbound_infos` (`tag`);
-- Create "traffic_snapshots" table
CREATE TABLE `traffic_snapshots` (
  `id` integer NULL PRIMARY KEY AUTOINCREMENT,
  `email` text NOT NULL,
  `uplink` integer NULL DEFAULT 0,
  `downlink` integer NULL DEFAULT 0,
  `total` integer NULL DEFAULT 0,
  `created_at` datetime NULL
);
-- Create index "idx_traffic_snapshots_email" to table: "traffic_snapshots"
CREATE INDEX `idx_traffic_snapshots_email` ON `traffic_snapshots` (`email`);
-- Create "users" table
CREATE TABLE `users` (
  `id` integer NULL PRIMARY KEY AUTOINCREMENT,
  `email` text NOT NULL,
  `uuid` text NOT NULL,
  `protocol` text NOT NULL,
  `inbound_tag` text NOT NULL,
  `level` integer NULL DEFAULT 0,
  `expiry` datetime NULL,
  `quota_bytes` integer NULL DEFAULT 0,
  `created_at` datetime NULL,
  `updated_at` datetime NULL
);
-- Create index "idx_users_inbound_tag" to table: "users"
CREATE INDEX `idx_users_inbound_tag` ON `users` (`inbound_tag`);
-- Create index "idx_users_email" to table: "users"
CREATE UNIQUE INDEX `idx_users_email` ON `users` (`email`);
