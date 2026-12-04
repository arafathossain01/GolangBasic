package main

import "fmt"

func add(num1 int, num2 int) int {
	sum := num1 + num2
	return sum
}

func work(num1 int, num2 int) (int, int) { // num1 , num2 --> parameters
	mul := num1 * num2
	div := num1 / num2

	return mul, div
}

func init() {
	fmt.Println("This is init function and it call first.")
}

func main() {
	result := add(10, 20) // 10,20 --> argument

	fmt.Println("Sum =", result)

	result1, result2 := work(20, 10)

	fmt.Println("Multiplication =", result1, "\nDivision =", result2)
}
