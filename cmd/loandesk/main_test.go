package main

import (
	"strings"
	"testing"
)

func TestRunSameOutput(t *testing.T) {
	const want = `Loaded 12 books from ../../books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
`
	for _, workers := range []int{1, 2, 8} {
		var out strings.Builder
		if err := run(&out, "../../books.csv", workers, 3); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Errorf("workers %d: got\n%s", workers, out.String())
		}
	}
}

func TestRunBadWorkers(t *testing.T) {
	var out strings.Builder
	err := run(&out, "../../books.csv", 0, 3)
	if err == nil || err.Error() != "-workers must be at least 1, got 0" {
		t.Fatalf("got %v", err)
	}
}
