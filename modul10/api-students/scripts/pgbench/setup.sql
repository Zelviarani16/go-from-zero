INSERT INTO students (nim, name) SELECT 'LT'||lpad(g::text,4,'0'), 'Mahasiswa Uji '||g FROM generate_series(1,30) g ON CONFLICT (nim) DO NOTHING;
DELETE FROM supervisions WHERE student_id IN (SELECT id FROM students WHERE nim LIKE 'LT%');
UPDATE supervisors s SET supervised_count=(SELECT COUNT(*) FROM supervisions v WHERE v.supervisor_id=s.id);
INSERT INTO supervisors (name, quota) VALUES ('LT Pembimbing A',3),('LT Pembimbing B',20),('LT Pembimbing C',20)
 ON CONFLICT (name) DO UPDATE SET quota=EXCLUDED.quota;
UPDATE supervisors SET quota=3 WHERE name='LT Pembimbing A';
UPDATE supervisors SET quota=20 WHERE name IN ('LT Pembimbing B','LT Pembimbing C');
