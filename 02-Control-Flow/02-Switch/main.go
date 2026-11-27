package main
import "fmt"

func main(){
	marks := 45
	 switch {
	 case marks >=80:
		fmt.Println("A+")
	 case marks >= 79:
		fmt.Println("A")
	 default:
		fmt.Println("Faield")
	 }
}