package service

import (
	"errors"
	"fmt"

	"latihan-fiber/app/model"
)

// Message adalah isi pesan yang dikirim mailer.
type Message struct {
	To      string
	Subject string
	Body    string
}

var errUnknownEvent = errors.New("jenis event tidak dikenal")

func BuildMessage(eventType string, e model.EnrollmentEvent, user model.User) (Message, error) {
	label := e.CourseCode + " " + e.CourseName
	var subject, line string
	switch eventType {
	case model.EventEnrollmentCreated:
		subject = "KRS: berhasil terdaftar di " + label
		line = "Anda berhasil terdaftar di " + label + "."
	case model.EventEnrollmentDropped:
		subject = "KRS: keluar dari " + label
		line = "Anda telah keluar dari " + label + "."
	case model.EventEnrollmentSwapped:
		from := e.FromCourseCode + " " + e.FromCourseName
		subject = "KRS: pindah dari " + from + " ke " + label
		line = "Anda pindah dari " + from + " ke " + label + "."
	default:
		return Message{}, fmt.Errorf("%w: %q", errUnknownEvent, eventType)
	}
	return Message{
		To:      user.Email,
		Subject: subject,
		Body:    "Halo " + user.Username + ",\n\n" + line + "\n",
	}, nil
}
