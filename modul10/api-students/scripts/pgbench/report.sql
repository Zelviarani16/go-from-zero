SELECT s.name, s.quota, s.supervised_count AS penghitung,
 (SELECT COUNT(*) FROM supervisions v WHERE v.supervisor_id=s.id) AS baris,
 CASE WHEN s.supervised_count=(SELECT COUNT(*) FROM supervisions v WHERE v.supervisor_id=s.id) AND s.supervised_count<=s.quota THEN 'konsisten' ELSE 'TIDAK KONSISTEN' END AS status
FROM supervisors s WHERE s.name LIKE 'LT %' ORDER BY s.id;
