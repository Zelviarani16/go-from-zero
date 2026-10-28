DELETE FROM supervisions
WHERE student_id IN (SELECT id FROM students WHERE nim LIKE 'LT%');

UPDATE supervisors s
SET supervised_count = (SELECT COUNT(*) FROM supervisions v WHERE v.supervisor_id = s.id);
