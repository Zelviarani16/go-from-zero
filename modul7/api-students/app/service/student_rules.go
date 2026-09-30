package service

import (
	"api-students/app/model"
)

// NIM tidak dapat diubah lewat PATCH.
func ApplyPatch(current model.Student, req model.PatchStudentRequest) model.Student {
	if req.Name != nil {
		current.Name = *req.Name
	}
	if req.Grade != nil {
		current.Grade = *req.Grade
	}
	if req.IsActive != nil {
		current.IsActive = *req.IsActive
	}
	return current
}

func IsEmptyPatch(req model.PatchStudentRequest) bool {
	return req.Name == nil && req.Grade == nil && req.IsActive == nil
}