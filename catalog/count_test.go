package catalog

import (
	"fmt"
	"testing"
	"testing/synctest"
)

var snapshot = []Book{
	{ID: 42}, {ID: 7, LoanDays: 30}, {ID: 0},
	{ID: 18, LoanDays: 5}, {ID: 23}, {ID: 51},
}

func TestCounts(t *testing.T) {
	tests := []struct {
		name  string
		books []Book
		want  int
	}{
		{"empty", nil, 0},
		{"all available", []Book{{ID: 1}, {ID: 2}, {ID: 3}}, 3},
		{"all on loan", []Book{{ID: 1, LoanDays: 1}, {ID: 2, LoanDays: 2}}, 0},
		{"only ID 0", []Book{{ID: 0}}, 1},
		{"lecture snapshot", snapshot, 4},
	}
	for _, tt := range tests {
		for _, workers := range []int{1, 2, 8} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, workers), func(t *testing.T) {
				report := Collect(Run(tt.books, workers, nil))
				if err := report.Verify(tt.books); err != nil {
					t.Fatal(err)
				}
				seq := Sequential(tt.books)
				mutex := WithMutex(tt.books, workers)
				if seq != tt.want || mutex != tt.want || report.Available != tt.want {
					t.Fatalf("sequential %d, mutex %d, channel %d, want %d",
						seq, mutex, report.Available, tt.want)
				}
			})
		}
	}
}

func TestVerifyRejects(t *testing.T) {
	books := []Book{{ID: 1}, {ID: 2}}
	tests := []struct {
		name   string
		report Report
	}{
		{"missing ID", Report{Records: 1, Available: 1, Seen: map[int]int{1: 1}}},
		{"duplicate ID", Report{Records: 2, Available: 2, Seen: map[int]int{1: 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.report.Verify(books) == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestRunCancelUnread(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(snapshot, 2, done)
		synctest.Wait() // every goroutine is now blocked
		close(done)
		synctest.Wait() // every goroutine has reacted

		select {
		case r, ok := <-results:
			if ok {
				t.Fatalf("got %v, want closed channel", r)
			}
		default:
			t.Fatal("results is not closed")
		}
	})
}

func TestRunCancelAfterOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(snapshot, 2, done)
		if _, ok := <-results; !ok {
			t.Fatal("results closed too early")
		}
		close(done)
		for range results {
		}
	})
}

func TestPanicsWithoutWorkers(t *testing.T) {
	for name, call := range map[string]func(){
		"Run":       func() { Run(snapshot, 0, nil) },
		"WithMutex": func() { WithMutex(snapshot, 0) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected a panic")
				}
			}()
			call()
		})
	}
}
