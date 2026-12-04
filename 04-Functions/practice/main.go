package main

import (
	"fmt"
)

func printWelcomeMessage() {
	fmt.Println("Welcome to the application.")
}

func getUserName() string {
	var name string
	fmt.Print("Enter your name -")
	fmt.Scan(&name)
	return name
}

func getTwoNumbers() (int, int) {
	var num1 int
	var num2 int

	fmt.Print("Enter first number -")
	fmt.Scan(&num1)
	fmt.Print("Enter second number -")
	fmt.Scan(&num2)

	return num1, num2
}

func add(number1 int, number2 int) int {
	sum := number1 + number2
	return sum

}

func display(name string, sum int) {
	fmt.Println("\n\nYour name is", name)
	fmt.Println("Summation is ", sum)

}

func goodBye() {
	fmt.Println("Thank you for using application.")
	fmt.Println("Good bye")
}
func main() {
	printWelcomeMessage()
	name := getUserName()
	number1, number2 := getTwoNumbers()
	sum := add(number1, number2)
	display(name, sum)
	goodBye()

}
