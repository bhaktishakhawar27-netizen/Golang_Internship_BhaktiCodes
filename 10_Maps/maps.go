package main

import "fmt"

func main() {
	fmt.Println("Maps!")
	//maps are unordered collection of key value pairs
	//key is unique
	//value can be duplicate
	//mutable
	//dynamic
	//map is reference type
	//map is like dictionary in python
	//map is like object in js
	//map is like hash table in java
	//map is like associative array in php
	//map is like hash map in c++
	//map ->hash,object,dict,associative array,hash map

	//creatinng a map
	m := make(map[string]string)
	//adding key value pairs to map
	//setting an element
	m["name"] = "Go lang"

	//get an element
	fmt.Println(m["name"])

}
