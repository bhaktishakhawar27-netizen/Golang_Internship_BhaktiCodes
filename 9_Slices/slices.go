package main

import (
	"fmt"
	"slices"
)

//slice is dynamic arrays
//mutable
//most used construct in go
//+ useful methods

func main() {
	fmt.Println("*****Slices*********")
	//uninitialized slice is nill
	var numsss []int
	fmt.Println(numsss == nil)

	fmt.Println(len(numsss))

	var numss = make([]int, 2)
	fmt.Println(numss == nil)

	//CCAPACITY  ->maximum nos of elements can fit
	fmt.Println(cap(numss))

	//initial capacity starting int, 2, 5)2 should be default
	var nums = make([]int, 0, 5)
	fmt.Println(cap(nums))

	nums = append(nums, 1)
	nums = append(nums, 111)
	nums = append(nums, 561)
	nums = append(nums, 213)
	nums = append(nums, 5361)
	nums = append(nums, 2133)

	fmt.Println(nums)
	fmt.Println(cap(nums))
	fmt.Println(len(nums)) //[1 111 561 213 5361 2133]
	// it doubles the capaciity
	// as sloife is dynamic
	nums[0] = 3
	//like this we create slices
	a := []int{}
	a = append(nums, 1)
	a = append(nums, 111)
	fmt.Println(a)
	fmt.Println(cap(a))
	fmt.Println(len(a))
	fmt.Println("***********************")

	var b = make([]int, 2, 5)
	b[0] = 3
	b[1] = 1
	//panic: runtime error: index out of range [0] with length 0
	fmt.Println(b)
	fmt.Println(cap(b))
	fmt.Println(len(b))

	//copy function
	var c = make([]int, 0, 5)
	var d = make([]int, len(c))
	c = append(c, 2)
	fmt.Println(c, d)

	//cpy
	copy(d, c)
	fmt.Println(c, d)

	//slice operator
	var e = []int{1, 2, 3, 4, 5}
	fmt.Println(e[0:2]) //slice operator divides from 0 index
	fmt.Println(e[:1])
	fmt.Println(e[:2])
	fmt.Println(e[1:2])

	//slice
	var f = []int{1, 2, 6}
	var g = []int{1, 2}
	fmt.Println("@@@@@@@@@@@@@@@")
	fmt.Println(slices.Equal(f, g)) //returns boolean if both slices are equal or not

	//2D SLICES
	var h = [][]int{{1, 2}, {3, 4}}
	fmt.Println(h)

}
