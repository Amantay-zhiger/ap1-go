// Package catalog keeps books in order and finds them by ID.
package catalog

import (
	"errors"
	"fmt"
	"strings"
)

// Book is one record in the catalog.
type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

// String makes fmt.Println print a book nicely (fmt.Stringer).
func (b Book) String() string {
	return fmt.Sprintf("#%d %s - %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

// Errors the caller can check with errors.Is.
var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

// Finder is anything that can look up a book by ID.
type Finder interface {
	FindByID(id int) (Book, error)
}

// Catalog stores books in a slice (order) and an index map (fast lookup).
type Catalog struct {
	books []Book
	byID  map[int]int
}

// Compile-time check: *Catalog satisfies Finder.
var _ Finder = (*Catalog)(nil)

// New returns an empty catalog that is ready to use.
func New() *Catalog {
	return &Catalog{byID: make(map[int]int)}
}

// Add puts a book at the end. A book with an ID that already exists is rejected.
func (c *Catalog) Add(b Book) error {
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}
	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

// FindByID returns the book with this ID or ErrNotFound.
func (c *Catalog) FindByID(id int) (Book, error) {
	i, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return c.books[i], nil
}

// Len returns the number of books.
func (c *Catalog) Len() int {
	return len(c.books)
}

// All returns a copy of the books in order.
func (c *Catalog) All() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

// Rename updates the title of the book with the given ID.
func (c *Catalog) Rename(id int, title string) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("rename %d: %w", id, ErrNotFound)
	}
	c.books[i].Title = title
	return nil
}

// Search returns books whose title contains q (case-insensitive), keeping order.
func (c *Catalog) Search(q string) []Book {
	needle := strings.ToLower(q)
	var matches []Book
	for _, b := range c.books {
		if strings.Contains(strings.ToLower(b.Title), needle) {
			matches = append(matches, b)
		}
	}
	return matches
}

// Remove deletes the book with the given ID and updates indices in byID.
func (c *Catalog) Remove(id int) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("remove %d: %w", id, ErrNotFound)
	}
	c.books = append(c.books[:i], c.books[i+1:]...)
	delete(c.byID, id)
	for idx := i; idx < len(c.books); idx++ {
		c.byID[c.books[idx].ID] = idx
	}
	return nil
}

// SliceCatalog is a second Finder implementation backed only by a slice.
type SliceCatalog struct {
	books []Book
}

var _ Finder = (*SliceCatalog)(nil)

// Add appends a book to SliceCatalog.
func (s *SliceCatalog) Add(b Book) {
	s.books = append(s.books, b)
}

// FindByID searches for a book linearly by ID.
func (s *SliceCatalog) FindByID(id int) (Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
}
