-- Run each block in Adminer or psql, recording both plans and execution times.
DROP INDEX IF EXISTS idx_components_published_uptime_id;
ANALYZE components;
EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM components WHERE status = 'published' AND uptime_percent >= 99.99::real ORDER BY uptime_percent ASC NULLS LAST, id ASC LIMIT 20 OFFSET 0;
CREATE INDEX idx_components_published_uptime_id ON components (uptime_percent, id) WHERE status = 'published';
ANALYZE components;
EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM components WHERE status = 'published' AND uptime_percent >= 99.99::real ORDER BY uptime_percent ASC NULLS LAST, id ASC LIMIT 20 OFFSET 0;
