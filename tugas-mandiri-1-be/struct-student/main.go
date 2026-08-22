package main

import (
	"fmt"
)

type Student struct {
	ID			int
	Name		string
	Grade		float64
	IsActive	bool
}

// GetInfo membaca data, tidak merubah apapun -> value receiver
// Sudah cukup dan lebih aman (nggak bisa sengaja/nggak sengaja ubah data)
func (s Student) GetInfo() string {
	status := "tidak aktif" // var status yg hidup di func saja
	if s.IsActive {
		status = "aktif"
	}
	return fmt.Sprintf("[%d] %s - nilai: %.2f - status: %s", s.ID, s.Name, s.Grade, status)
}

// VALUE RECEIVER
// UpdateGrade MENGUBAH field Grade -> WAJIB pointer receiver, kalau
// value receiver yang keubah cuma salinan lokal, bukan data aslinya
func (s *Student) UpdateGrade(grade float64) {
	s.Grade = grade
} 

func (s *Student) Activate() {
	s.IsActive = true
}

// POINTER RECEIVER
func (s *Student) Deactivate() {
	s.IsActive = false
}

func main() {
	mhs := Student{ID: 1, Name: "Zelvia", Grade: 80.0, IsActive: false}

	fmt.Println("sebelum:", mhs.GetInfo())

	mhs.UpdateGrade(95.5)
	mhs.Activate()
	fmt.Println("sesudah update & activate:", mhs.GetInfo())

	mhs.Deactivate()
	fmt.Println("sesudah deactivate:", mhs.GetInfo())
}