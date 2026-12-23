// Create a slice of 5 integers and print all elements.\

package main

import "fmt"

func main() {
	var num []int = []int{10, 20, 30, 40, 50}
	fmt.Println("Numbers in slices are", num)

	// Create a slice of 5 numbers and print its length.
	fmt.Println("Length of Slice:", len(num))
	fmt.Println("Capacity of Slice:", cap(num))

	//Create a slice and change its third element to 100.

	num[2] = 100
	fmt.Println("After changing the third element:", num)

	//Add 3 new elements using append().
	num = append(num, 60)
	num = append(num, 70)
	num = append(num, 80)
	fmt.Println("After adding 3 elements using append()=", num)

	//Print all elements using a for loop.
	for i := 0; i < len(num); i++ {
		fmt.Println("  Postion ", i, num[i])
	}

	//Print index and value using range.
	for index, value := range num {
		fmt.Println("Index:", index, "Value:", value)
	}

	//Print only the first 3 elements.
	result := num[:3]
	fmt.Println("Print only the first 3 elements: ", result)

	//Create a slice using make() and capacity 10
	a := make([]int, 10)
	a = append(a, 20)
	fmt.Println("capacity of slice A is", cap(a))
	fmt.Println("Length of slice A is", len(a))

	//Copy one slice into another.
	c := copy(a, num)
	fmt.Println("Copy function:", c)

	//Find the sum of all slice elements.
	var sum int
	for i := 0; i < len(a); i++ {
		sum += a[i]
	}
	fmt.Println(num)
	fmt.Println("A slice is:", a)
	fmt.Println("Sum of A slice:", sum)
}
