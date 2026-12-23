// Searching an Element in Slice
package main

import "fmt"

func main() {
	num := []int{10, 20, 30, 40, 100}
	flag := true
	var search int
	fmt.Println("Enter the number to search in slice:")
	fmt.Scan(&search)

	for i := 0; i < len(num); i++ {
		if num[i] == search {
			flag = false
			fmt.Println("Number found at index", i+1)
			break
		}
	}
	if flag {
		fmt.Println("No number found in slice")
	}
}
