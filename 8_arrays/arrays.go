package main

import "fmt"

// numbered sequence of specific length
func main() {
	fmt.Println("**********Arrays Program*********")
	fmt.Println("int-> 0,string->", ("empty string"), "bool-> false")
	// declare
	var nums [4]int
	fmt.Println("Array length", len(nums))

	//add
	nums[0] = 1

	//get
	fmt.Println(nums[0])

	//print arrays
	fmt.Println(nums)
	//zero values are added in string

	var vals [4]bool
	fmt.Println(vals)
	//default value is false in boolean
	vals[2] = true
	fmt.Println(vals)

	var name [3]string
	name[0] = "Golang"
	fmt.Println(name)

	//add element in declaration
	//to declare it in single line
	numss := [3]int{1, 2, 3}
	fmt.Println(numss)

	//2D arrays
	numsss := [2][2]int{{3, 4}, {5, 6}}
	fmt.Println(numsss)

	//************Arrrayysss************
	//we doesnt use arrya we use slices
	//fixed size ,that is predictable
	//memory optimizattion
	//constant time access

}
