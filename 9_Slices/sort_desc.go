// Sorting a Slice in Descending Order
package main

import (
	"fmt"
	"sort"
)

func main() {
	num := []int{10, 20, 40, 70, 60}
	sort.Sort(sort.Reverse(sort.IntSlice(num)))
	fmt.Println("Descending order:", num)
}
