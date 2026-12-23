// Sorting a Slice in Ascending Order
package main

import (
	"fmt"
	"sort"
)

func main() {
	num := []int{50, 40, 30, 10, 20}
	sort.Ints(num)
	fmt.Println(num)
}
