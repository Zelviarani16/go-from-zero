package service

import (
	"strings"
	"unicode"

	"api-students/app/model"
)

var commonPasswords = map[string]struct{}{
	"password":    {},
	"password123": {},
	"12345678":    {},
	"qwerty123":   {},
	"abc12345":    {},
}

func checkPasswordStrength(password string) string {
	if len(password) < 8 {
		return "password minimal 8 karakter"
	}

	hasLetter := false
	hasDigit := false
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter {
		return "password harus mengandung minimal satu huruf"
	}
	if !hasDigit {
		return "password harus mengandung minimal satu angka"
	}

	if _, ok := commonPasswords[strings.ToLower(password)]; ok {
		return "password terlalu umum, gunakan kombinasi yang lebih unik"
	}

	return ""
}

func ValidateRegister(req model.RegisterRequest) map[string]string {
	errs := map[string]string{}

	if strings.TrimSpace(req.Username) == "" {
		errs["username"] = "username tidak boleh kosong"
	} else {
		for _, r := range req.Username {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				errs["username"] = "username hanya boleh mengandung huruf, angka, dan underscore"
				break
			}
		}
	}

	if strings.TrimSpace(req.Email) == "" {
		errs["email"] = "email tidak boleh kosong"
	} else if !strings.Contains(req.Email, "@") || !strings.Contains(req.Email, ".") {
		errs["email"] = "format email tidak valid"
	}

	if msg := checkPasswordStrength(req.Password); msg != "" {
		errs["password"] = msg
	}

	return errs
}

func ValidateLogin(req model.LoginRequest) map[string]string {
	errs := map[string]string{}

	if strings.TrimSpace(req.Username) == "" {
		errs["username"] = "username tidak boleh kosong"
	}
	if strings.TrimSpace(req.Password) == "" {
		errs["password"] = "password tidak boleh kosong"
	}

	return errs
}
