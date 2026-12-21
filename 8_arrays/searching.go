// Searching an Element in an Array
package main

import (
	"fmt"
)

func main() {
	var no int
	var value int
	var i int
	var j int
	//var num [6]int
	num := make([]int, 0)
	fmt.Println("ENter how many elemts do you want to insert:")
	fmt.Scan(&no)
	fmt.Println("ENter array elements:")
	for i = 0; i <= no-1; i++ {
		fmt.Scan(&value)
		num = append(num, value)
	}
	var searchno int = 0
	var flag bool = false
	fmt.Println("Enter the number to be search:")
	fmt.Scan(&searchno)
	for i := 0; i < no; i++ {
		if num[i] == searchno {

			j = i
			flag = true
			break
		}

	}
	if flag == false {
		fmt.Println("Number not found")
	} else {
		fmt.Println("Searched numberr", searchno, j+1)
	}
}
