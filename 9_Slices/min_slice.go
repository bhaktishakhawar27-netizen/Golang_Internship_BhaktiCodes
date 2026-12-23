// Finding Maximum and Minimum in Slice
package main

import "fmt"

func main() {
	num := []int{10, 20, 40, 2, 8, -1}
	var min int = num[0]
	for i := 0; i < len(num); i++ {
		if num[i] < min {
			min = num[i]
		}
	}
	fmt.Println("Minimum number is ", min)
}
