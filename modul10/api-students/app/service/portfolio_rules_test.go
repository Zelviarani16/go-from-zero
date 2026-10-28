package service

import (
	"reflect"
	"testing"
)

func TestNormalizeList(t *testing.T) {
	got := NormalizeList([]string{"Go", " go ", "PostgreSQL", "", "  ", "MongoDB", "postgresql"})
	want := []string{"go", "postgresql", "mongodb"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeList = %q, want %q", got, want)
	}
	if got := NormalizeList(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil harus menjadi slice kosong non-nil, dapat %#v", got)
	}
}

func TestParseCertificateDate(t *testing.T) {
	d, err := ParseCertificateDate("2025-03-09")
	if err != nil || d.Year() != 2025 || d.Month() != 3 || d.Day() != 9 {
		t.Fatalf("tanggal sah gagal diparse: %v %v", d, err)
	}
	for _, bad := range []string{"09-03-2025", "2025/03/09", "2025-13-01", ""} {
		if _, err := ParseCertificateDate(bad); err == nil {
			t.Fatalf("%q seharusnya ditolak", bad)
		}
	}
}
