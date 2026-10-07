package helper

import (
	"errors"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

var tahunAkademikPattern = regexp.MustCompile(`^(\d{4})/(\d{4})-(Ganjil|Genap)$`)

func newValidator() *validator.Validate {
	v := validator.New()

	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})

	_ = v.RegisterValidation("digits", func(fl validator.FieldLevel) bool {
		for _, r := range fl.Field().String() {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	})

	_ = v.RegisterValidation("angkatanwajar", func(fl validator.FieldLevel) bool {
		year := int(fl.Field().Int())
		if year < 2000 || year > 9999 {
			return false
		}
		return year <= time.Now().Year()
	})

	_ = v.RegisterValidation("tahunakademik", func(fl validator.FieldLevel) bool {
		m := tahunAkademikPattern.FindStringSubmatch(fl.Field().String())
		if m == nil {
			return false
		}
		y1, err1 := strconv.Atoi(m[1])
		y2, err2 := strconv.Atoi(m[2])
		if err1 != nil || err2 != nil {
			return false
		}
		return y2 == y1+1
	})

	return v
}

func ValidateStruct(s any) map[string][]string {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var invalid *validator.InvalidValidationError
	if errors.As(err, &invalid) {
		return map[string][]string{"_": {"Objek yang divalidasi tidak sah"}}
	}

	var fieldErrors validator.ValidationErrors
	if !errors.As(err, &fieldErrors) {
		return map[string][]string{"_": {"Validasi gagal"}}
	}

	result := make(map[string][]string, len(fieldErrors))
	for _, fe := range fieldErrors {
		result[fe.Field()] = append(result[fe.Field()], messageFor(fe))
	}
	return result
}

func messageFor(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		if fe.Kind() == reflect.String {
			return "Minimal " + fe.Param() + " karakter"
		}
		return "Nilai minimal " + fe.Param()
	case "max":
		if fe.Kind() == reflect.String {
			return "Maksimal " + fe.Param() + " karakter"
		}
		return "Nilai maksimal " + fe.Param()
	case "len":
		return "Harus tepat " + fe.Param() + " karakter"
	case "digits":
		return "Hanya boleh berisi angka"
	case "angkatanwajar":
		return "Angkatan harus 4 digit dan tidak lebih besar dari tahun berjalan"
	case "tahunakademik":
		return "Format harus YYYY/YYYY-Ganjil atau YYYY/YYYY-Genap, tahun kedua = tahun pertama + 1"
	default:
		return "Tidak memenuhi aturan " + fe.Tag()
	}
}
