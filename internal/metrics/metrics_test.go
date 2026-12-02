package metrics

import (
	"sync"
	"testing"
	"time"
)

func TestHistoryWrapsInTimeOrder(t *testing.T) {
	s := NewStore(3)
	start := time.Now()
	for i := range 5 {
		s.Publish(Snapshot{Timestamp: start.Add(time.Duration(i) * time.Second), CPU: CPU{Usage: float64(i)}})
	}
	all := s.History(time.Time{})
	if len(all) != 3 {
		t.Fatalf("ring length = %d, want 3", len(all))
	}
	for i, p := range all {
		if p.CPU != float64(i+2) {
			t.Fatalf("point %d = %v", i, p.CPU)
		}
	}
	if got := s.History(start.Add(3 * time.Second)); len(got) != 2 {
		t.Fatalf("filtered history length = %d", len(got))
	}
	all[0].CPU = 1000
	if s.History(time.Time{})[0].CPU != 2 {
		t.Fatal("History must return an independent slice")
	}
}

func TestSlowSubscriberDoesNotBlockCollector(t *testing.T) {
	s := NewStore(10)
	ch, unsubscribe := s.Subscribe()
	done := make(chan struct{})
	go func() {
		for range 100 {
			s.Publish(Snapshot{Timestamp: time.Now()})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("slow client blocked the collector")
	}
	select {
	case <-ch:
	default:
		t.Fatal("subscriber did not receive a snapshot")
	}
	unsubscribe()
	unsubscribe()
}

func TestConcurrentReadersAndPublishers(t *testing.T) {
	s := NewStore(32)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100 {
				s.Publish(Snapshot{Timestamp: time.Now()})
				s.Latest()
				s.History(time.Time{})
				_, stop := s.Subscribe()
				stop()
			}
		})
	}
	wg.Wait()
	if len(s.History(time.Time{})) != 32 {
		t.Fatal("ring capacity was not preserved")
	}
}
