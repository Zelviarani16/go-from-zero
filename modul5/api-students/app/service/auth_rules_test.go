package service

import (
	"testing"

	"api-students/app/model"
)

// tidak membuat fiber.Ctx - murni menguji business rules.

func TestCheckPasswordStrength(t *testing.T) {
	cases := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"terlalu pendek", "rhs123", true},
		{"tanpa angka", "rahasiasaja", true},
		{"tanpa huruf", "12345678", true},
		{"password umum", "password123", true},
		{"valid", "rahasia123", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := checkPasswordStrength(tc.password)
			if tc.wantErr && msg == "" {
				t.Errorf("%q: harap ditolak, tapi lolos", tc.password)
			}
			if !tc.wantErr && msg != "" {
				t.Errorf("%q: harap lolos, tapi ditolak: %s", tc.password, msg)
			}
		})
	}
}

func TestValidateRegister(t *testing.T) {
	errs := ValidateRegister(model.RegisterRequest{
		Username: "", Email: "bukan-email", Password: "pendek",
	})
	if len(errs) != 3 {
		t.Fatalf("harap 3 error (username, email, password), dapat %d: %v", len(errs), errs)
	}

	errsValid := ValidateRegister(model.RegisterRequest{
		Username: "budi", Email: "budi@mail.com", Password: "rahasia123",
	})
	if len(errsValid) != 0 {
		t.Fatalf("tidak seharusnya ada error untuk input valid: %v", errsValid)
	}
}

func TestValidateRegister_UsernameKarakterTidakValid(t *testing.T) {
	errs := ValidateRegister(model.RegisterRequest{
		Username: "budi!!!", Email: "budi@mail.com", Password: "rahasia123",
	})
	if _, ada := errs["username"]; !ada {
		t.Error("username dengan karakter simbol seharusnya ditolak")
	}
}

func TestValidateLogin(t *testing.T) {
	errs := ValidateLogin(model.LoginRequest{Username: "", Password: ""})
	if len(errs) != 2 {
		t.Fatalf("harap 2 error (username, password), dapat %d: %v", len(errs), errs)
	}

	errsValid := ValidateLogin(model.LoginRequest{Username: "sari", Password: "apapun"})
	if len(errsValid) != 0 {
		t.Fatalf("tidak seharusnya ada error untuk input lengkap: %v", errsValid)
	}
}
