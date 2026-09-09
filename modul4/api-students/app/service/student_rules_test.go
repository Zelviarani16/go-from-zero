package service

import (
	"testing"

	"api-students/app/model"
)

// Ketiga pengujian ini tidak menyalakan server, tidak menyentuh database,
// dan tidak membuat fiber.Ctx sama sekali.

func TestCountTotalPages(t *testing.T) {
	cases := []struct{ total, limit, want int }{
		{0, 10, 0},
		{1, 10, 1},
		{10, 10, 1},
		{11, 10, 2},
		{137, 20, 7},
	}
	for _, tc := range cases {
		if got := CountTotalPages(tc.total, tc.limit); got != tc.want {
			t.Errorf("total=%d limit=%d: harap %d, dapat %d", tc.total, tc.limit, tc.want, got)
		}
	}
}

func TestValidateCreate(t *testing.T) {
	errs := ValidateCreate(model.CreateStudentRequest{NIM: "", Name: "", Grade: 9.9})
	if len(errs) != 3 {
		t.Fatalf("harap 3 error (nim, name, grade), dapat %d: %v", len(errs), errs)
	}

	errsValid := ValidateCreate(model.CreateStudentRequest{NIM: "434241018", Name: "Zelvia", Grade: 3.8})
	if len(errsValid) != 0 {
		t.Fatalf("tidak seharusnya ada error untuk input valid: %v", errsValid)
	}
}

func TestApplyPatch(t *testing.T) {
	initial := model.Student{ID: 1, NIM: "434241018", Name: "Zelvia", Grade: 3.8, IsActive: true}
	nilaiBaru := 4.0

	result, errs := ApplyPatch(initial, model.PatchStudentRequest{Grade: &nilaiBaru})
	if len(errs) != 0 {
		t.Fatalf("tidak seharusnya ada error: %v", errs)
	}
	if result.Grade != 4.0 {
		t.Errorf("grade seharusnya berubah menjadi 4.0, dapat %v", result.Grade)
	}
	if result.Name != "Zelvia" {
		t.Error("field yang tidak dikirim seharusnya tidak berubah")
	}
	if result.NIM != "434241018" {
		t.Error("NIM tidak boleh berubah lewat PATCH")
	}
}
