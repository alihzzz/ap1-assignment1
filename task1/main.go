package main

import (
	"fmt"
	"time"
)

const CalWidth = 21

func lastDay(year int, month time.Month) int {
	date := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	return date.Day()
}

func PrintCalendar(year int, month time.Month, mark int) {
	title := fmt.Sprintf("%s %d", month, year)
	spaces := (CalWidth - len(title)) / 2
	for i := 0; i < spaces; i++ {
		fmt.Print(" ")
	}
	fmt.Println(title)

	fmt.Println(" Mo Tu We Th Fr Sa Su")

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	weekday := int(first.Weekday())
	column := (weekday + 6) % 7

	for i := 0; i < column; i++ {
		fmt.Print("   ")
	}

	days := lastDay(year, month)
	for day := 1; day <= days; day++ {
		if day == mark {
			fmt.Printf("*%2d", day)
		} else {
			fmt.Printf("%3d", day)
		}

		column++
		if column == 7 {
			fmt.Println()
			column = 0
		}
	}

	if column != 0 {
		fmt.Println()
	}
}

func CountDays(year int, month time.Month) (workdays, weekend int) {
	days := lastDay(year, month)
	for day := 1; day <= days; day++ {
		date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

		switch date.Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}
	return workdays, weekend
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()

	w, e := CountDays(2026, time.September)
	fmt.Printf("September 2026: %d workdays, %d weekend days\n", w, e)
	w, e = CountDays(2027, time.February)
	fmt.Printf("February 2027: %d workdays, %d weekend days\n", w, e)
}
