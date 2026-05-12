package session

import (
	"context"
	"testing"
)

type repoStub struct {
	next    int64
	records map[int64]Record
	events  []Event
}

func newRepoStub() *repoStub {
	return &repoStub{next: 1, records: make(map[int64]Record)}
}

func (r *repoStub) Create(ctx context.Context, record Record) (Record, error) {
	record.ID = r.next
	r.next++
	r.records[record.ID] = record
	return record, nil
}

func (r *repoStub) Get(ctx context.Context, id int64) (Record, error) {
	return r.records[id], nil
}

func (r *repoStub) List(ctx context.Context, limit int) ([]Record, error) {
	items := make([]Record, 0, len(r.records))
	for _, record := range r.records {
		items = append(items, record)
	}
	return items, nil
}

func (r *repoStub) Search(ctx context.Context, query string, limit int) ([]Record, error) {
	return r.List(ctx, limit)
}

func (r *repoStub) UpdateStatus(ctx context.Context, id int64, status string) error {
	record := r.records[id]
	record.Status = status
	r.records[id] = record
	return nil
}

func (r *repoStub) AddEvent(ctx context.Context, event Event) (Event, error) {
	event.ID = int64(len(r.events) + 1)
	r.events = append(r.events, event)
	return event, nil
}

func (r *repoStub) ListEvents(ctx context.Context, sessionID int64, limit int) ([]Event, error) {
	items := make([]Event, 0)
	for _, event := range r.events {
		if event.SessionID == sessionID {
			items = append(items, event)
		}
	}
	return items, nil
}

func TestForkCreatesNewSessionWithTimelineEvent(t *testing.T) {
	repo := newRepoStub()
	service := NewService(repo)
	source, err := service.Create(context.Background(), "Fix tests", "Fix tests", "powershell", "C:\\work")
	if err != nil {
		t.Fatalf("create source: %v", err)
	}

	fork, err := service.Fork(context.Background(), source.ID, "")
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	if fork.ID == source.ID {
		t.Fatalf("expected distinct fork id")
	}
	if fork.Objective != source.Objective {
		t.Fatalf("expected objective %q, got %q", source.Objective, fork.Objective)
	}
	if len(repo.events) != 1 || repo.events[0].Type != "session_forked" {
		t.Fatalf("expected session_forked event, got %#v", repo.events)
	}
}
