package main

import (
	"fmt"

	"catalogapp/catalog"
)

// B1. Struct Member
type Member struct {
	ID    int
	Name  string
	Email string
}

func printScore(scores map[string]int, name string) {
	v, ok := scores[name]
	switch {
	case !ok:
		fmt.Printf("%s: no such student\n", name)
	case v == 0:
		fmt.Printf("%s: score 0 (present)\n", name)
	default:
		fmt.Printf("%s: score %d\n", name, v)
	}
}

func countByYear(books []catalog.Book) map[int]int {
	counts := make(map[int]int)
	for _, b := range books {
		counts[b.Year]++
	}
	return counts
}

func runBasic() {
	fmt.Println("=== Basic ===")

	// B1
	m1 := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}
	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@example.com"
	fmt.Printf("B1: %+v | %+v\n", m1, m2)

	// B2: предсказание до запуска: s(2,3), t(3,3), u(4,6)
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Printf("B2: len/cap s=%d/%d t=%d/%d u=%d/%d\n",
		len(s), cap(s), len(t), cap(t), len(u), cap(u))

	// B3
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	printScore(scores, "aigerim")
	printScore(scores, "daniyar")
	printScore(scores, "timur")

	// B4
	books := []catalog.Book{
		{ID: 1, Title: "Go", Author: "A", Year: 2022},
		{ID: 2, Title: "Web", Author: "B", Year: 2022},
		{ID: 3, Title: "DB", Author: "C", Year: 2024},
	}
	years := countByYear(books)
	fmt.Println("B4 books from 2022:", years[2022])
}
