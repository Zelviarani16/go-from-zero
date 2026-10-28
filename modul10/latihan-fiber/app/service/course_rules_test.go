package service

import "testing"

func TestWithinCreditLimit(t *testing.T) {
	cases := []struct {
		name          string
		taken, adding int
		want          bool
	}{
		{"kosong tambah 3", 0, 3, true},
		{"tepat 24", 21, 3, true},
		{"melewati 24", 22, 3, false},
		{"sudah 24 tambah 1", 24, 1, false},
		{"sudah 24 tambah 0", 24, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WithinCreditLimit(tc.taken, tc.adding); got != tc.want {
				t.Fatalf("WithinCreditLimit(%d, %d) = %v, want %v", tc.taken, tc.adding, got, tc.want)
			}
		})
	}
}

func TestCreditsAfterSwap(t *testing.T) {
	if got := CreditsAfterSwap(24, 3, 3); got != 24 {
		t.Fatalf("pindah kelas sama SKS harus tetap 24, dapat %d", got)
	}
	if got := CreditsAfterSwap(24, 2, 4); got != 26 {
		t.Fatalf("pindah ke kelas lebih besar harus 26, dapat %d", got)
	}
	if got := CreditsAfterSwap(10, 4, 2); got != 8 {
		t.Fatalf("pindah ke kelas lebih kecil harus 8, dapat %d", got)
	}
}
