// Dupliate elements
package main

import "fmt"

func main() {

	num := []int{10, 20, 30, 10, 40, 20, 50}

	seen := make(map[int]bool)

	fmt.Println("Duplicate Elements:")

	for _, value := range num {

		if seen[value] {

			fmt.Println(value)

		} else {

			seen[value] = true

		}
	}
}
