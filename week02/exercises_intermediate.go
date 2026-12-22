package main

import (
	"fmt"

	"catalogapp/catalog"
)

// I1. Fix the bug: receiver должен быть *Shelf, иначе append меняет копию.
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

// I2. Group by author
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	grouped := make(map[string][]catalog.Book)
	for _, b := range books {
		grouped[b.Author] = append(grouped[b.Author], b)
	}
	return grouped
}

// I4. emptyFinder
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

func runIntermediate() {
	fmt.Println("=== Intermediate ===")

	// I1
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println("I1 shelf len:", len(sh.titles))

	// I2
	books := []catalog.Book{
		{ID: 1, Title: "Book A", Author: "Alice", Year: 2021},
		{ID: 2, Title: "Book B", Author: "Bob", Year: 2022},
		{ID: 3, Title: "Book C", Author: "Alice", Year: 2024},
	}
	grouped := byAuthor(books)
	for _, b := range grouped["Alice"] {
		fmt.Println("I2 Alice:", b.Title)
	}

	// I3: предсказание: nums[:2] имеет cap 4, поэтому append(a, 99) перезапишет nums[2] -> [1 2 99 4]
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println("I3 nums:", nums)

	// I4: show выведет "not found: 5"
	show(emptyFinder{}, 5)
}
