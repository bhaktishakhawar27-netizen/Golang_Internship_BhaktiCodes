// Count Even and Odd Numbers
package main

import "fmt"

func main() {
	num := []int{10, 20, 21, 67, 55, 30, 40, 50}
	var even, odd int
	for i := 0; i < len(num); i++ {
		if num[i]%2 == 0 {
			even++
		} else {
			odd++
		}
	}
	fmt.Println("Even nos", even)
	fmt.Println("Odd nos:", odd)

}
