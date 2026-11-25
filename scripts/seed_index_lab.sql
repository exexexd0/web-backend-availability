-- Run after migration and seed.sql. Idempotent for lab-generated records.
INSERT INTO components (name, description, status, image_url, video_url, config_type, uptime_percent, system_impact, created_at, formed_at, creator_id)
SELECT 'Лабораторная услуга ' || n, 'Тестовая конфигурация для исследования индекса', 'published', '', '',
       (ARRAY['Single Node','Clustering','Replication'])[(n % 3)+1],
       (90 + (n % 10000)::numeric / 1000)::real, (n % 100)::real, now(), now(), u.id
FROM generate_series(1, 100001) AS n CROSS JOIN LATERAL (SELECT id FROM users ORDER BY id LIMIT 1) u
WHERE NOT EXISTS (SELECT 1 FROM components WHERE name = 'Лабораторная услуга 1');
ANALYZE components;
