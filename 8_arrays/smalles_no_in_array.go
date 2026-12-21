// Finding the Smallest Element in an Array
package main

import "fmt"

func main() {
	var num [5]int = [5]int{10, -1, 30, 30, 40}
	smallest_no := num[0]

	for i := 0; i < len(num); i++ {

		if num[i] <= smallest_no {
			smallest_no = num[i]

		}
	}
	fmt.Println("Smallest Number", smallest_no)
}
