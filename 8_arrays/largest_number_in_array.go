// Finding the Largest Element in an Array
package main

import "fmt"

func main() {
	numbers := [6]int{45, 12, 12, 89, 100, 67}
	largest_no := numbers[0]
	for i := 0; i < len(numbers); i++ {
		for j := 1; j < len(numbers); j++ {
			if largest_no < numbers[j] {
				largest_no = numbers[j]
			}
		}

	}
	fmt.Println("Largest Number Is", largest_no)

}
