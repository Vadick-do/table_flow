UPDATE table_flow.tables AS t SET status = 'free', version = t.version + 1, updated_at = NOW()
WHERE t.status = 'reserved' AND EXISTS (
    SELECT 1 FROM table_flow.queue_entries AS q
    WHERE q.assigned_table_id = t.id AND q.status IN ('called', 'confirmed', 'delayed')
);
UPDATE table_flow.queue_entries SET assigned_table_id = NULL, version = version + 1, updated_at = NOW()
WHERE assigned_table_id IS NOT NULL AND status IN ('called', 'confirmed', 'delayed');

DROP INDEX table_flow.idx_web_push_ticket_endpoint;
DROP INDEX table_flow.uq_queue_active_table;
DROP INDEX table_flow.idx_queue_hold_until;
ALTER TABLE table_flow.queue_entries DROP COLUMN hold_until;
