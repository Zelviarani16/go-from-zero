package service

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/hibiken/asynq"

	"latihan-fiber/app/model"
)

// fakeEnqueuer menggantikan *asynq.Client: tanpa Redis, dan dapat
// diperintahkan gagal pada panggilan ke-N.
type fakeEnqueuer struct {
	calls  int
	failOn int   // nomor panggilan (mulai dari 1) yang gagal; 0 = tidak pernah
	err    error // error yang dikembalikan pada panggilan yang gagal
	jobs   []model.NotificationJob
}

func (f *fakeEnqueuer) EnqueueContext(
	ctx context.Context, task *asynq.Task, opts ...asynq.Option,
) (*asynq.TaskInfo, error) {
	f.calls++

	var job model.NotificationJob
	if err := json.Unmarshal(task.Payload(), &job); err != nil {
		return nil, err
	}
	f.jobs = append(f.jobs, job)

	if f.failOn != 0 && f.calls == f.failOn {
		return nil, f.err
	}
	return &asynq.TaskInfo{}, nil
}

func outboxEvents(ids ...int64) []model.OutboxEvent {
	result := make([]model.OutboxEvent, 0, len(ids))
	for _, id := range ids {
		result = append(result, model.OutboxEvent{
			ID: id, EventType: model.EventEnrollmentCreated, Payload: []byte(`{"user_id":1}`),
		})
	}
	return result
}

// Uji E5: id event yang gagal di-enqueue TIDAK boleh ikut dikembalikan,
// karena id inilah yang nanti ditandai published_at.
func TestPublishBatchReturnsOnlyEventsEnqueuedSuccessfully(t *testing.T) {
	queue := &fakeEnqueuer{failOn: 2, err: errors.New("redis mati")}
	relay := &OutboxRelay{queue: queue}

	ids, err := relay.publishBatch(context.Background(), outboxEvents(10, 11, 12))

	if err == nil {
		t.Fatal("harapan error karena enqueue kedua gagal")
	}
	if !reflect.DeepEqual(ids, []int64{10}) {
		t.Fatalf("id ter-publish = %v, harapan [10]", ids)
	}
	if queue.calls != 2 {
		t.Errorf("enqueue dipanggil %d kali, harapan 2 (berhenti pada kegagalan pertama)", queue.calls)
	}
}

func TestPublishBatchAllSucceed(t *testing.T) {
	queue := &fakeEnqueuer{}
	relay := &OutboxRelay{queue: queue}

	ids, err := relay.publishBatch(context.Background(), outboxEvents(1, 2, 3))

	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	if !reflect.DeepEqual(ids, []int64{1, 2, 3}) {
		t.Fatalf("id ter-publish = %v", ids)
	}
}

// TaskID yang sudah ada berarti event itu sudah pernah di-publish: bagi
// relay itu sama dengan berhasil.
func TestPublishBatchTaskIDConflictCountsAsPublished(t *testing.T) {
	queue := &fakeEnqueuer{failOn: 1, err: asynq.ErrTaskIDConflict}
	relay := &OutboxRelay{queue: queue}

	ids, err := relay.publishBatch(context.Background(), outboxEvents(5))

	if err != nil {
		t.Fatalf("konflik TaskID seharusnya bukan error, dapat %v", err)
	}
	if !reflect.DeepEqual(ids, []int64{5}) {
		t.Fatalf("id ter-publish = %v, harapan [5]", ids)
	}
}

// Uji E2: payload task adalah JSON dari NotificationJob.
func TestPublishCarriesNotificationJobAsJSON(t *testing.T) {
	queue := &fakeEnqueuer{}
	relay := &OutboxRelay{queue: queue}

	if err := relay.publish(context.Background(), outboxEvents(42)[0]); err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	if len(queue.jobs) != 1 {
		t.Fatalf("jumlah task = %d, harapan 1", len(queue.jobs))
	}
	got := queue.jobs[0]
	if got.OutboxID != 42 || got.EventType != model.EventEnrollmentCreated {
		t.Errorf("job tidak sesuai: %+v", got)
	}
}
