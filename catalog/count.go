package catalog

import (
	"fmt"
	"sync"
)

// Result is what a worker reports for one book.
type Result struct {
	ID        int
	Available bool
}

// feed is the only sender on jobs, so it is the one that closes it.
func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, b := range books {
		select {
		case jobs <- b:
		case <-done:
			return
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for b := range jobs {
		select {
		case results <- Result{ID: b.ID, Available: b.Available()}:
		case <-done:
			return
		}
	}
}

// Run starts one producer and the workers and returns the results channel
// at once. Closing done stops all goroutines. A nil done never cancels.
func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic(fmt.Sprintf("catalog.Run: workers must be at least 1, got %d", workers))
	}
	jobs := make(chan Book)
	results := make(chan Result)

	var wg sync.WaitGroup
	wg.Go(func() { feed(books, jobs, done) })
	for range workers {
		wg.Go(func() { worker(jobs, results, done) })
	}

	// The coordinator is the only goroutine that closes results.
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

// Report summarizes the results of one run.
type Report struct {
	Records   int         // results received
	Available int         // results with Available == true
	Seen      map[int]int // results received for each book ID
}

// Collect reads until results is closed.
func Collect(results <-chan Result) Report {
	report := Report{Seen: make(map[int]int)}
	for r := range results {
		report.Records++
		report.Seen[r.ID]++
		if r.Available {
			report.Available++
		}
	}
	return report
}

// Verify checks that there is exactly one result for every book and that
// the available count matches Sequential.
func (r Report) Verify(books []Book) error {
	if r.Records != len(books) {
		return fmt.Errorf("got %d results for %d books", r.Records, len(books))
	}
	for _, b := range books {
		if n := r.Seen[b.ID]; n != 1 {
			return fmt.Errorf("book %d has %d results, want 1", b.ID, n)
		}
	}
	if want := Sequential(books); r.Available != want {
		return fmt.Errorf("available count is %d, want %d", r.Available, want)
	}
	return nil
}

// WithMutex counts available books with a shared counter.
// Worker k checks indices k, k+workers, k+2*workers and so on.
func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic(fmt.Sprintf("catalog.WithMutex: workers must be at least 1, got %d", workers))
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex // protects count
		count int
	)
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					count++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return count
}
