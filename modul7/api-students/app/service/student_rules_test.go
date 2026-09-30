package service

import (
	"errors"
	"testing"

	"api-students/app/model"
	"api-students/app/repository"
)

func TestApplyPatch(t *testing.T) {
	initial := model.Student{ID: 1, NIM: "434241018", Name: "Zelvia", Grade: 3.8, IsActive: true}
	nilaiBaru := 4.0

	result := ApplyPatch(initial, model.PatchStudentRequest{Grade: &nilaiBaru})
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

func TestIsEmptyPatch(t *testing.T) {
	if !IsEmptyPatch(model.PatchStudentRequest{}) {
		t.Error("body tanpa field harus dianggap kosong")
	}
	nama := "Zelvia"
	if IsEmptyPatch(model.PatchStudentRequest{Name: &nama}) {
		t.Error("body dengan satu field tidak boleh dianggap kosong")
	}
}

func TestTranslateError(t *testing.T) {
	if err := translateError(repository.ErrNotFound, "mahasiswa"); err == nil {
		t.Fatal("ErrNotFound harus menjadi error")
	}
	if err := translateError(repository.ErrDuplicate, "mahasiswa"); err == nil {
		t.Fatal("ErrDuplicate harus menjadi error")
	}
	// Error yang tidak dikenal TIDAK BOLEH menjadi nil (fail closed).
	if err := translateError(errors.New("koneksi putus"), "mahasiswa"); err == nil {
		t.Fatal("error tak dikenal harus menjadi Internal, bukan nil")
	}
}
