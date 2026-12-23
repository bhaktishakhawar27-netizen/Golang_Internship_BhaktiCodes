// Write a Go program to create a map and display its elements.
package main

import "fmt"

func main() {
	num := map[int]string{1: "Bhakti", 2: "Sakshi", 3: "Guruprasad"}
	fmt.Println(num)

	//Write a Go program to insert multiple key-value pairs into a Map and display them
	a := make(map[int]string)
	a[1] = "Bhakti Shakhawar"
	a[2] = "Sakshi Shakhawar"
	a[3] = "Guru Shakhawar"
	fmt.Println(a)

	//Accessing Elements from a Map.
	fmt.Println(a[1])
	fmt.Println(a[2])

	//Update an Element in a Map
	a[3] = "Akshara"
	fmt.Println("After updating", a)

	//Delete an Element from a Map
	delete(a, 3)
	fmt.Println("After deleting", a)

	//Find the Length of a Map
	fmt.Println("Length of A map:", len(a))

	//Program 7: Check Whether a Key Exists
	value, ok := a[2]
	if ok {
		fmt.Println("Key found", value)
	} else {
		fmt.Println("Not found")
	}

	//Display All Keys and Values
	for key, value := range a {
		fmt.Println(key, value)
	}

	//Display Only Keys
	for key := range a {
		fmt.Println("Keys", key)
	}

	var sum string
	//Display Only Valuesand  sum
	for _, value := range a {
		fmt.Println("VAlues:", value)
		sum += value
	}
	fmt.Println(sum)
	var sum1 int
	for key := range a {
		fmt.Println("Keys", key)
		sum1 += key
	}
	fmt.Println(sum1)

}
