package main

import "fmt"

type Book struct {
	ID        int
	Title     string
	Year      int
	Available bool
}

func Filter(books []Book, keep func(Book) bool) []Book {
	var result []Book
	for _, b := range books {
		if keep(b) {
			result = append(result, b)
		}
	}
	return result
}

func Paginate(books []Book, page, size int) ([]Book, int, error) {
	if page < 1 || size < 1 {
		return nil, 0, fmt.Errorf("page and size must be positive, got page=%d size=%d", page, size)
	}

	total := (len(books) + size - 1) / size
	if total == 0 {
		total = 1
	}
	if page > total {
		return nil, 0, fmt.Errorf("page %d out of range 1-%d", page, total)
	}

	lo := (page - 1) * size
	hi := lo + size
	if hi > len(books) {
		hi = len(books)
	}

	return books[lo:hi:hi], total, nil
}

func RemoveByID(books []Book, id int) ([]Book, bool) {
	var result []Book
	found := false
	for _, book := range books {
		if book.ID == id {
			found = true
		} else {
			result = append(result, book)
		}
	}
	return result, found
}

func InsertAt(books []Book, i int, b Book) ([]Book, error) {
	if i < 0 || i > len(books) {
		return nil, fmt.Errorf("index %d out of range 0-%d", i, len(books))
	}
	var result []Book
	for index, book := range books {
		if index == i {
			result = append(result, b)
		}
		result = append(result, book)
	}
	if i == len(books) {
		result = append(result, b)
	}
	return result, nil
}

func ids(books []Book) []int {
	result := []int{}
	for _, b := range books {
		result = append(result, b.ID)
	}
	return result
}

func main() {
	books := []Book{
		{1, "The Gopher's Handbook", 2026, true},
		{2, "Concurrency in Practice", 2019, false},
		{3, "Web Apps with Gin", 2024, true},
		{4, "Databases for Gophers", 2021, true},
		{5, "Testing in Go", 2018, true},
		{6, "Clean Go Code", 2023, false},
		{7, "Go Patterns", 2025, true},
	}

	recent := Filter(books, func(b Book) bool {
		return b.Available && b.Year >= 2020
	})
	fmt.Println("available since 2020:", ids(recent))

	_, total, _ := Paginate(books, 1, 3)
	for p := 1; p <= total; p++ {
		page, _, _ := Paginate(books, p, 3)
		fmt.Printf("page %d/%d: %v\n", p, total, ids(page))
	}

	_, _, err := Paginate(books, 4, 3)
	fmt.Println("error:", err)
	_, _, err = Paginate(books, 1, 0)
	fmt.Println("error:", err)

	page, _, _ := Paginate(books, 1, 3)
	page = append(page, Book{ID: 99})
	fmt.Printf("after append to page 1, books[3].ID = %d | page: %v\n", books[3].ID, ids(page))

	removed, found := RemoveByID(books, 4)
	fmt.Println("remove 4:", ids(removed), found, "| original:", ids(books))
	_, found = RemoveByID(books, 42)
	fmt.Println("remove 42 found:", found)

	inserted, err := InsertAt(books, 0, Book{ID: 8})
	fmt.Println("insert at 0:", ids(inserted))
	_, err = InsertAt(books, 9, Book{ID: 8})
	fmt.Println("error:", err)
}
