package catalog

import (
	"errors"
	"sync"
)

// Errors returned by Registry. Test them with errors.Is.
var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

// EarlierLoan holds the books that were on loan when the catalog was loaded.
const EarlierLoan = "(earlier loan)"

// Registry tracks who holds each book.
type Registry struct {
	// mu protects loans. books is only written in NewRegistry.
	mu    sync.Mutex
	books map[int]bool   // known book IDs
	loans map[int]string // book ID -> member holding it
}

// NewRegistry builds a registry from the catalog.
func NewRegistry(books []Book) *Registry {
	r := &Registry{
		books: make(map[int]bool, len(books)),
		loans: make(map[int]string),
	}
	for _, b := range books {
		r.books[b.ID] = true
		if b.LoanDays > 0 {
			r.loans[b.ID] = EarlierLoan
		}
	}
	return r
}

// Borrow lends the book to member if nobody holds it.
func (r *Registry) Borrow(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.books[id] {
		return ErrNotFound
	}
	if _, onLoan := r.loans[id]; onLoan {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

// Return takes the book back from the member who holds it.
func (r *Registry) Return(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.books[id] {
		return ErrNotFound
	}
	if holder, onLoan := r.loans[id]; !onLoan || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

// Holder returns the member who holds the book.
func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	member, ok := r.loans[id]
	return member, ok
}

// Available returns the number of books not on loan.
func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.books) - len(r.loans)
}

// Total returns the number of books.
func (r *Registry) Total() int {
	return len(r.books)
}
