ALTER TABLE notifications ADD COLUMN IF NOT EXISTS source_event_id TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_notifications_source_event
    ON notifications(source_event_id) WHERE source_event_id <> '';
