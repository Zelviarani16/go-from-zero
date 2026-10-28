package service

import (
	"reflect"
	"testing"
)

func TestNormalizeTags(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"nil menjadi slice kosong", nil, []string{}},
		{"huruf kecil dan trim", []string{" Dosen-Jelas "}, []string{"dosen-jelas"}},
		{
			"duplikat dibuang, urutan pertama dipertahankan",
			[]string{"Tugas-Banyak", " dosen-jelas ", "tugas-banyak"},
			[]string{"tugas-banyak", "dosen-jelas"},
		},
		{"tag kosong dibuang", []string{"  ", "seru", ""}, []string{"seru"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeTags(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("NormalizeTags(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
