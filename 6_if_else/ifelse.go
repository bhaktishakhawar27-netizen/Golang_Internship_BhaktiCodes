package main

import "fmt"

func main() {
	age := 17

	if age >= 18 {
		fmt.Println("Person is an adult")
	} else {
		fmt.Println("Person is not an adult")
	}
	fmt.Println("-----------------")
	age2 := 16

	if age2 >= 18 {
		fmt.Println("Person is  an adult")
	} else if age >= 12 {
		fmt.Println("Person is teenager")
	} else {
		fmt.Println("Person is a kid")
	}
	fmt.Println("-------------")
	var role = "admin"
	var hasPermissions = true
	// or operator and operator also we can use
	if role == "admin" || hasPermissions {
		fmt.Println("Yes")
	}

	fmt.Println("--------------")

	//var declare inide if----- we can declare a variable inside if construct

	if age := 50; age >= 18 {
		fmt.Println("Person is  an adult", age)
	} else if age >= 12 {
		fmt.Println("Person is teenager", age)
	}

	//go doesnott have ternary operator;; you will have to use normal if else 1.22 version of go

}
