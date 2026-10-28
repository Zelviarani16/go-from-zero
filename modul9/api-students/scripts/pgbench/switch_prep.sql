DELETE FROM supervisions WHERE student_id IN (SELECT id FROM students WHERE nim LIKE 'LT%');
UPDATE supervisors SET quota=20 WHERE name IN ('LT Pembimbing A','LT Pembimbing B');
INSERT INTO supervisions (student_id, supervisor_id)
 SELECT s.id, CASE WHEN substr(s.nim,3)::int <= 10 THEN (SELECT id FROM supervisors WHERE name='LT Pembimbing A') ELSE (SELECT id FROM supervisors WHERE name='LT Pembimbing B') END
 FROM students s WHERE s.nim LIKE 'LT%' AND substr(s.nim,3)::int <= 20;
UPDATE supervisors s SET supervised_count=(SELECT COUNT(*) FROM supervisions v WHERE v.supervisor_id=s.id);
