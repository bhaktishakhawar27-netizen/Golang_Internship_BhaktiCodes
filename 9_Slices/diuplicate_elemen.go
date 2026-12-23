// Finding Duplicate Elements
package main

import "fmt"

func main() {
	num := []int{10, 20, 30, 5, 40}
	num2 := []int{20, 60, 5, 30}
	for i := 0; i < len(num); i++ {
		for j := 0; j < len(num2); j++ {
			if num[i] == num2[j] {
				fmt.Println("Duplicate elements:", num[i])
			}
		}
	}
}
