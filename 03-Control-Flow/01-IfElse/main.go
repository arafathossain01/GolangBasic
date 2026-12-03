package main

import "fmt"

func main() {
	marks := 45
	if marks > 100 {
		fmt.Println("Input is invalid.")
	} else if marks >= 80 {
		fmt.Println("You got A+")
	} else if marks >= 79{
		fmt.Println("You got A")
	} else if marks >= 69{
		fmt.Println("You got A-")
	} else if marks >=59{
		fmt.Println("You got B")
	}else if marks >=49{
		fmt.Println("Yot got C")
	}else if marks >=40{
		fmt.Println("You got D")
	}else {
		fmt.Println("You got F")
	}
}
