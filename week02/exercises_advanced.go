package main

import (
	"fmt"

	"catalogapp/catalog"
)

func runAdvanced() {
	fmt.Println("=== Advanced ===")

	c := catalog.New()
	_ = c.Add(catalog.Book{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015})
	_ = c.Add(catalog.Book{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022})
	_ = c.Add(catalog.Book{ID: 3, Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017})

	// A1. Rename (меняем только в одном месте — в c.books[i], индекс в byID не меняется)
	if err := c.Rename(2, "Let's Go Further"); err != nil {
		fmt.Println("A1 error:", err)
	}
	show(c, 2)

	// A2. Search
	found := c.Search("go")
	fmt.Printf("A2 matches for 'go': %d\n", len(found))
	for _, b := range found {
		fmt.Println("  -", b)
	}

	// A3. Remove middle book (ID 2), then find third (ID 3)
	if err := c.Remove(2); err != nil {
		fmt.Println("A3 error:", err)
	}
	show(c, 2)
	show(c, 3)

	// A4. SliceCatalog
	sc := &catalog.SliceCatalog{}
	sc.Add(catalog.Book{ID: 10, Title: "Go In Action", Author: "William Kennedy", Year: 2016})
	show(sc, 10)
}
