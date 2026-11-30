package main
import "fmt"

func main(){
	fmt.Print("Enter a value: ")
	var value int
	fmt.Scan(&value) // take input
	fmt.Println("The value is:", value) // give output
}