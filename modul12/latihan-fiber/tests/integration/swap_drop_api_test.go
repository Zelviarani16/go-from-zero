//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"latihan-fiber/app/model"
)

// ---- D.2.1: POST /enrollments/swap ke kelas yang sudah penuh ----

func TestSwapEndpoint_TargetFull_KeepsOldClass(t *testing.T) {
	a := newAPI(t)
	student := seedStudent(t)
	other := seedStudent(t)

	from := seedCourse(t, 3, 40)
	to := seedCourse(t, 3, 1) 

	if status, _ := a.enroll(t, student, from.ID); status != http.StatusCreated {
		t.Fatalf("daftar ke kelas asal: status = %d, seharusnya 201", status)
	}
	if status, _ := a.enroll(t, other, to.ID); status != http.StatusCreated {
		t.Fatalf("mahasiswa lain mengisi kelas tujuan: status = %d, seharusnya 201", status)
	}

	body := fmt.Sprintf(`{"from_course_id": %d, "to_course_id": %d}`, from.ID, to.ID)
	status, code := a.call(t, student, http.MethodPost, "/api/v1/enrollments/swap", body)
	if status != http.StatusConflict || code != "COURSE_FULL" {
		t.Fatalf("swap: dapat %d %s, seharusnya 409 COURSE_FULL", status, code)
	}

	if n := countRows(t, `SELECT COUNT(*) FROM enrollments WHERE user_id = $1 AND course_id = $2`,
		student.ID, from.ID); n != 1 {
		t.Errorf("pendaftaran di kelas asal = %d, seharusnya 1 (mahasiswa harus tetap di kelas lama)", n)
	}
	if n := countRows(t, `SELECT COUNT(*) FROM enrollments WHERE user_id = $1 AND course_id = $2`,
		student.ID, to.ID); n != 0 {
		t.Errorf("pendaftaran di kelas tujuan = %d, seharusnya 0", n)
	}
	if got := enrolledCount(t, from.ID); got != 1 {
		t.Errorf("enrolled_count kelas asal = %d, seharusnya 1", got)
	}
	if got := enrolledCount(t, to.ID); got != 1 {
		t.Errorf("enrolled_count kelas tujuan = %d, seharusnya 1", got)
	}
	if n := eventCount(t, student, model.EventEnrollmentSwapped); n != 0 {
		t.Errorf("event enrollment.swapped = %d, seharusnya 0", n)
	}
}

// ---- D.2.2: DELETE /courses/:id/enroll ----

func TestDropEndpoint_Success(t *testing.T) {
	a := newAPI(t)
	student := seedStudent(t)
	course := seedCourse(t, 3, 40)

	if status, _ := a.enroll(t, student, course.ID); status != http.StatusCreated {
		t.Fatalf("daftar: status = %d, seharusnya 201", status)
	}
	if got := enrolledCount(t, course.ID); got != 1 {
		t.Fatalf("enrolled_count sebelum keluar = %d, seharusnya 1", got)
	}

	status, _ := a.call(t, student, http.MethodDelete, "/api/v1/courses/"+strconv.Itoa(course.ID)+"/enroll", "")
	if status != http.StatusNoContent {
		t.Fatalf("keluar: status = %d, seharusnya 204", status)
	}

	if n := countRows(t, `SELECT COUNT(*) FROM enrollments WHERE user_id = $1 AND course_id = $2`,
		student.ID, course.ID); n != 0 {
		t.Errorf("baris enrollment = %d, seharusnya 0 (baris harus hilang)", n)
	}
	if got := enrolledCount(t, course.ID); got != 0 {
		t.Errorf("enrolled_count = %d, seharusnya 0 (berkurang satu)", got)
	}
	if n := eventCount(t, student, model.EventEnrollmentDropped); n != 1 {
		t.Errorf("event enrollment.dropped = %d, seharusnya tepat 1", n)
	}
}
