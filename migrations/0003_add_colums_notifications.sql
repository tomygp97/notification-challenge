ALTER TABLE notifications ADD COLUMN delivery_status ENUM('pending', 'sent', 'failed') NOT NULL DEFAULT 'pending';
ALTER TABLE notifications ADD COLUMN delivery_attempted_at TIMESTAMP NULL;
ALTER TABLE notifications ADD COLUMN delivered_at  TIMESTAMP NULL;
ALTER TABLE notifications ADD COLUMN delivery_error TEXT NULL;
