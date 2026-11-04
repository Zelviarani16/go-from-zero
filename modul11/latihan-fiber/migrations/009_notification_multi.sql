-- Migration 009: satu event boleh menghasilkan BANYAK notifikasi (D.2)
-- psql -U postgres -d praktikum_backend -f migrations/009_notification_multi.sql
--
-- Pada 008 idempotency key-nya UNIQUE (outbox_id): satu event = satu
-- notifikasi. Event course.quota_changed ditujukan ke seluruh peserta kelas,
-- sehingga satu outbox_id kini sah muncul beberapa kali -- satu kali per
-- penerima. Kuncinya menjadi pasangan (outbox_id, user_id): "event ini sudah
-- dikirimkan KE mahasiswa ini".
--
-- Mengapa bukan UNIQUE (user_id, outbox_id)? Urutan kolom menentukan index.
-- outbox_id di depan mempertahankan kemampuan index lama: pencarian per
-- outbox_id (query monitoring di modul, uji C.5) tetap memakai index ini.
-- Pencarian per mahasiswa sudah dilayani notifications_user_idx.
--
-- Data lama aman: sebelumnya outbox_id sudah unik, maka pasangan
-- (outbox_id, user_id) otomatis unik.
--
-- PENTING: terapkan bersamaan dengan kode baru. Claim lama memakai
-- ON CONFLICT (outbox_id); setelah migration ini constraint tersebut tidak
-- ada lagi dan INSERT-nya akan ditolak PostgreSQL (SQLSTATE 42P10).

BEGIN;

ALTER TABLE notifications
    DROP CONSTRAINT IF EXISTS notifications_outbox_unique;

ALTER TABLE notifications
    DROP CONSTRAINT IF EXISTS notifications_outbox_user_unique;

ALTER TABLE notifications
    ADD CONSTRAINT notifications_outbox_user_unique UNIQUE (outbox_id, user_id);

COMMIT;
