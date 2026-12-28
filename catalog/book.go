// Package catalog holds the logic of the library loan desk.
package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Book is one record of the catalog.
type Book struct {
	ID       int
	Title    string
	LoanDays int
}

// Available reports whether the book is on the shelf.
func (b Book) Available() bool {
	return b.LoanDays == 0
}

// LoadCSV reads books from CSV data with the header id,title,loan_days.
func LoadCSV(r io.Reader) ([]Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // checked below to keep our own error text

	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("line 1: missing header")
	}
	if err != nil {
		return nil, err
	}
	if !slices.Equal(header, []string{"id", "title", "loan_days"}) {
		return nil, errors.New("line 1: header must be id,title,loan_days")
	}

	var books []Book
	seen := make(map[int]int) // book ID -> line where it first appeared
	for {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return books, nil
		}
		if err != nil {
			return nil, err // csv.ParseError already names the line
		}
		line, _ := cr.FieldPos(0)

		book, err := parseBook(row)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if first, ok := seen[book.ID]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, book.ID, first)
		}
		seen[book.ID] = line
		books = append(books, book)
	}
}

func parseBook(row []string) (Book, error) {
	if len(row) != 3 {
		return Book{}, fmt.Errorf("expected 3 fields, got %d", len(row))
	}
	id, err := strconv.Atoi(row[0])
	if err != nil || id < 0 {
		return Book{}, fmt.Errorf("invalid id %q", row[0])
	}
	if strings.TrimSpace(row[1]) == "" {
		return Book{}, errors.New("empty title")
	}
	days, err := strconv.Atoi(row[2])
	if err != nil || days < 0 {
		return Book{}, fmt.Errorf("invalid loan_days %q", row[2])
	}
	return Book{ID: id, Title: row[1], LoanDays: days}, nil
}

// Sequential counts available books in one loop. It is the reference count.
func Sequential(books []Book) int {
	n := 0
	for _, b := range books {
		if b.Available() {
			n++
		}
	}
	return n
}
