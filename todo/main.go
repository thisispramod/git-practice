package main

// Implement:
//   FetchAll(ids []int, limit int, fetch func(id int) (string, error)) ([]string, error)

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

func FetchAll(ids []int, limit int, fetch func(id int) (string, error)) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}
	if limit <= 0 {
		limit = 1
	}

	out := make([]string, len(ids))
	errs := make([]error, len(ids))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	for i, id := range ids {
		wg.Add(1)
		go func(idx, itemID int) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			s, err := fetch(itemID)
			if err != nil {
				errs[idx] = fmt.Errorf("fetch %d: %w", itemID, err)
				return
			}
			out[idx] = s
		}(i, id)
	}

	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	return out, nil
}

// ── Used by the tests (no need to change) ──────────────────

var ErrBoom = errors.New("boom")

// tracker is a fake API: each call takes 20ms, and it records the most calls in flight at once.
// Negative ids fail with ErrBoom.
type tracker struct {
	mu       sync.Mutex
	inFlight int
	max      int
}

func (t *tracker) fetch(id int) (string, error) {
	t.mu.Lock()
	t.inFlight++
	if t.inFlight > t.max {
		t.max = t.inFlight
	}
	t.mu.Unlock()

	time.Sleep(20 * time.Millisecond)

	t.mu.Lock()
	t.inFlight--
	t.mu.Unlock()
	if id < 0 {
		return "", ErrBoom
	}
	return fmt.Sprintf("item-%d", id), nil
}
