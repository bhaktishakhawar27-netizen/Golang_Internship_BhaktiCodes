// Comparing Two Slices
package main

import "fmt"

func main() {
	num := []int{1, 2, 3, 4}
	num2 := []int{1, 2, 3, 4, 5}
	flag := true
	if len(num) != len(num2) {
		flag = false

	} else {
		for i := 0; i < len(num); i++ {
			if num[i] != num2[i] {
				flag = false
			}
		}
	}

	fmt.Println("**************Comparing two slices*******")
	if flag {
		fmt.Println("Slices are equal")
	} else {
		fmt.Println("Slices are not equal")
	}
}
