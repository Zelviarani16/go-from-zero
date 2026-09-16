CREATE TABLE IF NOT EXISTS students (
    id SERIAL PRIMARY KEY,
    nim VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    grade NUMERIC(3, 2) NOT NULL DEFAULT 0 CHECK (grade >= 0 AND grade <= 4),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- NIM wajib unik. Dijaga di sini, bukan hanya di kode Go, karena batasan
-- basis data tidak punya celah race condition seperti pemeriksaan manual
-- (dua permintaan POST dengan NIM sama yang datang nyaris bersamaan tetap
-- hanya akan meloloskan satu; basis data yang memutuskan siapa lebih dulu).
CREATE UNIQUE INDEX IF NOT EXISTS students_nim_key
    ON students (nim);

-- Indeks tambahan pada grade: mendukung filter rentang nilai
-- (?min_grade=&max_grade=) yang dipakai endpoint daftar mahasiswa,
-- supaya basis data tidak perlu memindai seluruh tabel untuk tiap query.
CREATE INDEX IF NOT EXISTS students_grade_idx
    ON students (grade);
