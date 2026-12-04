package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func FetchAll(ctx context.Context, ids []int) ([]string, error) {
	// Skip all work if the caller has already canceled the context.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fetchCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]string, len(ids))
	var wg sync.WaitGroup
	var once sync.Once
	var firstErr error
	for i, id := range ids {
		wg.Add(1)
		go func(index, id int) {
			defer wg.Done()

			result, err := fakeFetch(fetchCtx, id)
			if err != nil {
				// Save the first error before canceling the other calls.
				once.Do(func() {
					firstErr = err
					cancel()
				})
				return
			}

			results[index] = result
		}(i, id)
	}

	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func fakeFetch(ctx context.Context, id int) (string, error) {
	delay := 200 * time.Millisecond
	switch id {
	case 20:
		delay = 50 * time.Millisecond
	case 30:
		delay = 100 * time.Millisecond
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
		if id == 20 {
			return "", fmt.Errorf("fetch failed for id %d", id)
		}
		return fmt.Sprintf("user-%d", id), nil
	}
}

func main() {
	results, err := FetchAll(context.Background(), []int{10, 30, 40})
	fmt.Println(results, err) // [user-10 user-30 user-40] <nil>

	results, err = FetchAll(context.Background(), []int{10, 20, 30})
	fmt.Println(results, err) // [] fetch failed for id 20

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	results, err = FetchAll(ctx, []int{10, 20, 30})
	fmt.Println(results, err) // [] context canceled
}
