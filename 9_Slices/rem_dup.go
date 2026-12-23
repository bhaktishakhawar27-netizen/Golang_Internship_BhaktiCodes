// Remove duplicate from slice
package main

import "fmt"

func main() {

	num := []int{10, 20, 30, 20, 40, 10}

	result := []int{}

	for i := 0; i < len(num); i++ {

		found := false

		for j := 0; j < len(result); j++ {

			if num[i] == result[j] {

				found = true
				break
			}
		}

		if found == false {

			result = append(result, num[i])
		}
	}

	fmt.Println("Original Slice:", num)

	fmt.Println("After Removing Duplicates:", result)
}
