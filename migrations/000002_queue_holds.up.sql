ALTER TABLE table_flow.queue_entries ADD COLUMN hold_until TIMESTAMPTZ;

UPDATE table_flow.queue_entries AS q
SET hold_until = COALESCE(q.called_at, q.updated_at) + make_interval(mins => r.call_timeout_min)
FROM table_flow.restaurants AS r
WHERE q.restaurant_id = r.id AND q.status IN ('called', 'confirmed', 'delayed');

CREATE INDEX idx_queue_hold_until ON table_flow.queue_entries(hold_until)
    WHERE status IN ('called', 'confirmed', 'delayed');
CREATE UNIQUE INDEX uq_queue_active_table ON table_flow.queue_entries(assigned_table_id)
    WHERE status IN ('called', 'confirmed', 'delayed') AND assigned_table_id IS NOT NULL;

DELETE FROM table_flow.web_push_subscriptions AS older USING table_flow.web_push_subscriptions AS newer
WHERE older.queue_entry_id = newer.queue_entry_id AND older.endpoint = newer.endpoint
  AND (older.created_at, older.id) < (newer.created_at, newer.id);
CREATE UNIQUE INDEX idx_web_push_ticket_endpoint ON table_flow.web_push_subscriptions(queue_entry_id, endpoint);
