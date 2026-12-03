package main

import "fmt"

func getNumbers(num1 int, num2 int) (int, int) {
	sum := num1 + num2
	mul := num1 * num2

	return sum, mul
}

// higher order function
func operation(a int, b int, add func(p int, q int)) {
	add(a, b) // add func(p int, q int) => call back function
}

func operation1() func(x int, y int) {
	return add
}

func main() {

	result2, result3 := getNumbers(10, 20)
	fmt.Println("Return function: ", result2, result3)

	//anonymous function or IIFE function
	func(x int, y int) {
		z := x + y
		fmt.Println("Anonymous function: ", z)
	}(10, 20)

	operation(100, 200, add)

	result := operation1()
	result(10,20)
}
