// Sorting an Array in Ascending Order
package main

import "fmt"

func main() {
	var num [5]int = [5]int{55, 67, 89, 23, 54}

	for i := 0; i < len(num); i++ {
		for j := i + 1; j < len(num); j++ {
			if num[i] >= num[j] {
				temp := num[i]
				num[i] = num[j]
				num[j] = temp

			}
		}
	}
	fmt.Println(num)
}
