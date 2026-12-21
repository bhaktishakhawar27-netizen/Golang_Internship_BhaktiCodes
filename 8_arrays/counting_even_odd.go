// Counting Even and Odd Numbers in an Array
package main

import (
	"fmt"
)

func main() {
	numbers := make([]int, 0)
	var no, i, count, value, evenno, oddno int
	fmt.Println("enter no of elemts to be insert:")
	fmt.Scan(&no)
	fmt.Println("Enter the array elements:")
	for i = 0; i < no; i++ {
		fmt.Scan(&value)
		numbers = append(numbers, value)
	}
	for i = 0; i < no; i++ {
		if numbers[i]%2 == 0 {
			count++
			evenno = count
		}
		oddno = no - count

	}
	fmt.Println("even count", evenno)
	fmt.Println("odd count", oddno)
}
