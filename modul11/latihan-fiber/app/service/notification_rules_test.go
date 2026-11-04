package service

import (
	"errors"
	"testing"

	"latihan-fiber/app/model"
)

func TestBuildMessage(t *testing.T) {
	user := model.User{ID: 7, Username: "mhsuji", Email: "mhsuji@student.unair.ac.id"}

	tests := []struct {
		name        string
		eventType   string
		event       model.EnrollmentEvent
		wantSubject string
	}{
		{
			name:      "created",
			eventType: model.EventEnrollmentCreated,
			event: model.EnrollmentEvent{
				UserID: 7, CourseID: 2, CourseCode: "IF102", CourseName: "Basis Data Lanjut",
			},
			wantSubject: "KRS: berhasil terdaftar di IF102 Basis Data Lanjut",
		},
		{
			name:      "dropped",
			eventType: model.EventEnrollmentDropped,
			event: model.EnrollmentEvent{
				UserID: 7, CourseID: 2, CourseCode: "IF102", CourseName: "Basis Data Lanjut",
			},
			wantSubject: "KRS: keluar dari IF102 Basis Data Lanjut",
		},
		{
			name:      "swapped",
			eventType: model.EventEnrollmentSwapped,
			event: model.EnrollmentEvent{
				UserID: 7, CourseID: 4, CourseCode: "IF302", CourseName: "Keamanan Informasi",
				FromCourseCode: "IF102", FromCourseName: "Basis Data Lanjut",
			},
			wantSubject: "KRS: pindah dari IF102 Basis Data Lanjut ke IF302 Keamanan Informasi",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg, err := BuildMessage(tc.eventType, tc.event, user)
			if err != nil {
				t.Fatalf("error tak terduga: %v", err)
			}
			if msg.Subject != tc.wantSubject {
				t.Errorf("subject = %q, harapan %q", msg.Subject, tc.wantSubject)
			}
			if msg.To != user.Email {
				t.Errorf("penerima = %q, harapan %q", msg.To, user.Email)
			}
		})
	}
}

func TestBuildMessageUnknownEvent(t *testing.T) {
	_, err := BuildMessage("enrollment.bogus", model.EnrollmentEvent{}, model.User{})
	if !errors.Is(err, errUnknownEvent) {
		t.Fatalf("harapan errUnknownEvent, dapat %v", err)
	}
}

func TestBuildQuotaMessage(t *testing.T) {
	user := model.User{Username: "mhsuji", Email: "mhsuji@student.unair.ac.id"}
	event := model.QuotaChangedEvent{
		CourseID: 13, CourseCode: "IF399", CourseName: "Kelas Rebutan", Quota: 8,
	}

	msg := BuildQuotaMessage(event, user)

	want := "KRS: kuota IF399 Kelas Rebutan berubah menjadi 8"
	if msg.Subject != want {
		t.Errorf("subject = %q, harapan %q", msg.Subject, want)
	}
	if msg.To != user.Email {
		t.Errorf("penerima = %q, harapan %q", msg.To, user.Email)
	}
}
