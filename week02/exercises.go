package main

import (
	"fmt"

	"catalogapp/catalog"
)

// B1
type Member struct {
	ID          int
	Name, Email string
}

// I1: the receiver must be a pointer (*Shelf)
type Shelf struct{ titles []string }

func (s *Shelf) Add(t string) { s.titles = append(s.titles, t) }

// I2
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	out := make(map[string][]catalog.Book)
	for _, b := range books {
		out[b.Author] = append(out[b.Author], b)
	}
	return out
}

// I4
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func runExercises() {
	fmt.Println("\n--- B1 ---")
	m1 := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}
	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@example.com"
	fmt.Printf("%+v\n%+v\n", m1, m2)

	fmt.Println("--- B2 ---")
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	fmt.Println("--- B3 ---")
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]
		switch {
		case !ok:
			fmt.Println(name, "no such student")
		case score == 0:
			fmt.Println(name, "score 0 (present)")
		default:
			fmt.Println(name, "score", score)
		}
	}

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
	}

	fmt.Println("--- B4 ---")
	perYear := make(map[int]int)
	for _, b := range books {
		perYear[b.Year]++
	}
	fmt.Println("books from 2022:", perYear[2022])

	fmt.Println("--- I1 ---")
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))

	fmt.Println("--- I2 ---")
	for _, b := range byAuthor(books)["Alex Edwards"] {
		fmt.Println(b.Title)
	}

	fmt.Println("--- I3 ---")
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	fmt.Println("--- I4 ---")
	show(emptyFinder{}, 7)

	c := catalog.New()
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("--- A1 ---")
	if err := c.Rename(1, "The Go Book"); err != nil {
		fmt.Println("error:", err)
	}
	show(c, 1)
	fmt.Println(c.Rename(42, "X"))

	fmt.Println("--- A2 ---")
	for _, b := range c.Search("LET'S") {
		fmt.Println(b)
	}

	fmt.Println("--- A3 ---")
	if err := c.Remove(2); err != nil {
		fmt.Println("error:", err)
	}
	show(c, 3)
	show(c, 2)

	fmt.Println("--- A4 ---")
	show(&catalog.SliceCatalog{Books: books}, 2)
}
