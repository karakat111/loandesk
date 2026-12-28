package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestRegistryErrors(t *testing.T) {
	reg := NewRegistry([]Book{{ID: 1}, {ID: 2, LoanDays: 3}})

	steps := []struct {
		name string
		got  error
		want error
	}{
		{"borrow unknown", reg.Borrow(9, "a"), ErrNotFound},
		{"borrow earlier loan", reg.Borrow(2, "a"), ErrOnLoan},
		{"return unknown", reg.Return(9, "a"), ErrNotFound},
		{"return not on loan", reg.Return(1, "a"), ErrNotBorrowed},
		{"borrow free", reg.Borrow(1, "a"), nil},
		{"borrow taken", reg.Borrow(1, "b"), ErrOnLoan},
		{"return by other", reg.Return(1, "b"), ErrNotBorrowed},
		{"return by holder", reg.Return(1, "a"), nil},
	}
	for _, s := range steps {
		if !errors.Is(s.got, s.want) {
			t.Errorf("%s: got %v, want %v", s.name, s.got, s.want)
		}
	}
	if reg.Total() != 2 || reg.Available() != 1 {
		t.Errorf("total %d, available %d, want 2 and 1", reg.Total(), reg.Available())
	}
}

func TestBorrowSameBook(t *testing.T) {
	reg := NewRegistry([]Book{{ID: 1}})
	errs := make([]error, 100)
	start := make(chan struct{})

	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			<-start
			errs[i] = reg.Borrow(1, fmt.Sprint(i))
		})
	}
	close(start)
	wg.Wait()

	won := 0
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case !errors.Is(err, ErrOnLoan):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if won != 1 {
		t.Fatalf("%d goroutines got the book, want 1", won)
	}
}
