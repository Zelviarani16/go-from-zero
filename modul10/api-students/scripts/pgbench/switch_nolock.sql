SELECT id AS sid FROM students WHERE nim='LT'||lpad((:client_id+1)::text,4,'0') \gset
SELECT id AS pa FROM supervisors WHERE name='LT Pembimbing A' \gset
SELECT id AS pb FROM supervisors WHERE name='LT Pembimbing B' \gset
\set dir (:client_id / 10)
SELECT CASE WHEN :dir=0 THEN :pa ELSE :pb END AS frm, CASE WHEN :dir=0 THEN :pb ELSE :pa END AS tto \gset
BEGIN;
SELECT id FROM students WHERE id=:sid FOR UPDATE;
SELECT id FROM supervisors WHERE id=:frm FOR UPDATE;
SELECT pg_sleep(0.05);
SELECT id FROM supervisors WHERE id=:tto FOR UPDATE;
UPDATE supervisors SET supervised_count=supervised_count-1 WHERE id=:frm;
UPDATE supervisors SET supervised_count=supervised_count+1 WHERE id=:tto AND supervised_count<quota;
UPDATE supervisions SET supervisor_id=:tto WHERE student_id=:sid;
COMMIT;
