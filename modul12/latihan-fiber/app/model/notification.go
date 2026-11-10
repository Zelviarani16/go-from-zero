package model

import (
	"encoding/json"
	"time"
)

// Jenis event yang dicatat ke outbox.
const (
	EventEnrollmentCreated = "enrollment.created"
	EventEnrollmentDropped = "enrollment.dropped"
	EventEnrollmentSwapped = "enrollment.swapped"
)

// TaskSendNotification adalah nama task di queue Redis (asynq).
const TaskSendNotification = "notification:send"

// EnrollmentEvent adalah isi payload outbox untuk event KRS.
type EnrollmentEvent struct {
	UserID         int    `json:"user_id"`
	CourseID       int    `json:"course_id"`
	CourseCode     string `json:"course_code"`
	CourseName     string `json:"course_name"`
	FromCourseCode string `json:"from_course_code,omitempty"`
	FromCourseName string `json:"from_course_name,omitempty"`
}

// OutboxEntry adalah satu baris tabel outbox.
type OutboxEntry struct {
	ID        int64           `json:"id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

// NotificationJob adalah isi task yang dikirim relay ke queue.
type NotificationJob struct {
	OutboxID  int64           `json:"outbox_id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
}

// Notification adalah notifikasi yang sudah dikirim ke seorang mahasiswa.
type Notification struct {
	ID        int64     `json:"id"`
	OutboxID  int64     `json:"outbox_id"`
	UserID    int       `json:"user_id"`
	Channel   string    `json:"channel"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// QueueStats adalah isi GET /admin/queue. 
type QueueStats struct {
	OutboxPending int    `json:"outbox_pending"`
	OutboxRelayed int    `json:"outbox_relayed"`
	QueuePending  int    `json:"queue_pending"`
	QueueActive   int    `json:"queue_active"`
	QueueRetry    int    `json:"queue_retry"`
	QueueArchived int    `json:"queue_archived"`
	QueueError    string `json:"queue_error,omitempty"`
}
