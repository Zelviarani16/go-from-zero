package service

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"latihan-fiber/app/model"
)

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return b
}

func TestPlanDeliveriesEnrollmentHasOneRecipient(t *testing.T) {
	job := model.NotificationJob{
		OutboxID:  10,
		EventType: model.EventEnrollmentCreated,
		Payload: mustJSON(t, model.EnrollmentEvent{
			UserID: 7, CourseID: 2, CourseCode: "IF102", CourseName: "Basis Data Lanjut",
		}),
	}

	ids, build, err := planDeliveries(job)
	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	if !reflect.DeepEqual(ids, []int{7}) {
		t.Fatalf("penerima = %v, harapan [7]", ids)
	}

	msg, err := build(model.User{ID: 7, Email: "a@b.id"})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if msg.Subject != "KRS: berhasil terdaftar di IF102 Basis Data Lanjut" {
		t.Errorf("subject salah: %q", msg.Subject)
	}
}

func TestPlanDeliveriesQuotaHasManyRecipients(t *testing.T) {
	job := model.NotificationJob{
		OutboxID:  11,
		EventType: model.EventCourseQuotaChanged,
		Payload: mustJSON(t, model.QuotaChangedEvent{
			CourseID: 13, CourseCode: "IF399", CourseName: "Kelas Rebutan",
			Quota: 8, UserIDs: []int{3, 5, 9, 12, 20},
		}),
	}

	ids, build, err := planDeliveries(job)
	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	if !reflect.DeepEqual(ids, []int{3, 5, 9, 12, 20}) {
		t.Fatalf("penerima = %v", ids)
	}

	msg, err := build(model.User{ID: 3, Email: "a@b.id"})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if msg.Subject != "KRS: kuota IF399 Kelas Rebutan berubah menjadi 8" {
		t.Errorf("subject salah: %q", msg.Subject)
	}
}

func TestPlanDeliveriesRejectsUnknownEventAndBrokenPayload(t *testing.T) {
	_, _, err := planDeliveries(model.NotificationJob{
		OutboxID: 1, EventType: "enrollment.bogus", Payload: json.RawMessage(`{}`),
	})
	if !errors.Is(err, errUnknownEvent) {
		t.Errorf("event tak dikenal: harapan errUnknownEvent, dapat %v", err)
	}

	_, _, err = planDeliveries(model.NotificationJob{
		OutboxID: 2, EventType: model.EventCourseQuotaChanged, Payload: json.RawMessage(`{"user_ids":"bukan-array"}`),
	})
	if err == nil {
		t.Error("payload rusak seharusnya menghasilkan error")
	}
}
