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

func (b Book) String() string {
	return fmt.Sprintf("#%d %s — %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

// Finder is anything that can look up a book by ID.
type Finder interface {
	FindByID(id int) (Book, error)
}

var _ Finder = (*Catalog)(nil) // compile-time check

// Catalog stores books in a slice (order) and an index map (fast lookup).
type Catalog struct {
	books []Book
	byID  map[int]int // book ID -> position in books
}

func New() *Catalog {
	return &Catalog{byID: make(map[int]int)}
}

func (c *Catalog) Add(b Book) error {
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}
	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

func (c *Catalog) FindByID(id int) (Book, error) {
	i, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return c.books[i], nil
}

func (c *Catalog) Len() int { return len(c.books) }

// All returns a copy, so the caller cannot change the catalog.
func (c *Catalog) All() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

// Rename changes only the slice: the map stores positions, not books.
func (c *Catalog) Rename(id int, title string) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("rename %d: %w", id, ErrNotFound)
	}
	c.books[i].Title = title
	return nil
}

// Search returns books whose title contains q, ignoring case.
func (c *Catalog) Search(q string) []Book {
	var out []Book
	q = strings.ToLower(q)
	for _, b := range c.books {
		if strings.Contains(strings.ToLower(b.Title), q) {
			out = append(out, b)
		}
	}
	return out
}

// Remove deletes a book and updates the positions of the books after it.
func (c *Catalog) Remove(id int) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("remove %d: %w", id, ErrNotFound)
	}
	c.books = append(c.books[:i], c.books[i+1:]...)
	delete(c.byID, id)
	for j := i; j < len(c.books); j++ {
		c.byID[c.books[j].ID] = j
	}
	return nil
}

// SliceCatalog is a second Finder that searches with a loop.
type SliceCatalog struct{ Books []Book }

func (s *SliceCatalog) FindByID(id int) (Book, error) {
	for _, b := range s.Books {
		if b.ID == id {
			return b, nil
		}
	}
	return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
}
