SELECT id AS sid FROM students WHERE nim='LT'||lpad((:client_id+1)::text,4,'0') \gset
SELECT id AS pid FROM supervisors WHERE name='LT Pembimbing A' \gset
BEGIN;
SELECT supervised_count AS cnt, quota AS q FROM supervisors WHERE id=:pid \gset
SELECT (:cnt < :q)::int AS room \gset
\if :room
UPDATE supervisors SET supervised_count=:cnt+1 WHERE id=:pid;
INSERT INTO supervisions (student_id, supervisor_id) VALUES (:sid,:pid);
COMMIT;
\else
ROLLBACK;
\endif
