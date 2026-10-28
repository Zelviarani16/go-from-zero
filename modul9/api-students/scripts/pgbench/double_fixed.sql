SELECT id AS sid FROM students WHERE nim='LT0001' \gset
SELECT id AS pid FROM supervisors WHERE name = 'LT Pembimbing '||CASE :client_id % 3 WHEN 0 THEN 'A' WHEN 1 THEN 'B' ELSE 'C' END \gset
BEGIN;
SELECT id FROM students WHERE id=:sid FOR UPDATE;
WITH u AS (UPDATE supervisors SET supervised_count=supervised_count+1 WHERE id=:pid AND supervised_count<quota RETURNING id)
SELECT COALESCE((SELECT id FROM u),0) AS got \gset
\if :got > 0
INSERT INTO supervisions (student_id, supervisor_id) VALUES (:sid,:pid);
COMMIT;
\else
ROLLBACK;
\endif
