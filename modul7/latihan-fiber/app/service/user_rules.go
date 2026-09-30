package service

import (
	"latihan-fiber/app/model"
)

// Hanya aturan yang tidak dapat dinyatakan sebagai tag.

func ApplyPatch(current model.User, req model.PatchUserRequest) model.User {
	if req.Username != nil {
		current.Username = *req.Username
	}
	if req.Email != nil {
		current.Email = *req.Email
	}
	if req.IsActive != nil {
		current.IsActive = *req.IsActive
	}
	return current
}

// Aturan HUBUNGAN antar-field: setidaknya satu harus dikirim.
func IsEmptyPatch(req model.PatchUserRequest) bool {
	return req.Username == nil && req.Email == nil && req.IsActive == nil
}