package main

import (
	"fmt"
)

// function
func add(a int, b int) int {
	return a + b
}

func main() {
	var name string = "Mohit"
	age := 21

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)

	// ARRAY

	var arr [3]int = [3]int{10, 20, 30}

	fmt.Println(arr)

	// SLICE
	nums := []int{1, 2, 3, 4, 5}

	fmt.Println(nums)

	// append
	nums = append(nums, 6)

	fmt.Println(nums)
	// LOOP
	for i := 0; i < len(nums); i++ {
		fmt.Println(nums[i])
	}

	for index, value := range nums {
		fmt.Println(index, value)
	}
	// IF ELSE
	number := 10

	if number%2 == 0 {
		fmt.Println("Even")
	} else {
		fmt.Println("Odd")
	}

	// FUNCTION
	ans := add(5, 7)

	fmt.Println("Sum:", ans)
	// MAP
	myMap := make(map[string]int)

	myMap["java"] = 95
	myMap["go"] = 100

	fmt.Println(myMap)

	// access map
	fmt.Println(myMap["go"])

	// STRUCT
	type Person struct {
		name string
		age  int
	}

	p1 := Person{
		name: "Mohit",
		age:  21,
	}

	fmt.Println(p1)

	// POINTER
	x := 100

	ptr := &x

	fmt.Println("Value:", x)
	fmt.Println("Address:", ptr)
	fmt.Println("Pointer Value:", *ptr)

	// change using pointer
	*ptr = 500

	fmt.Println("Updated:", x)

}