package main

import "fmt"

func main(){
	// Print message
	fmt.Println("Welcome to first project")
	//Get user name
	var name string
	fmt.Println("Enter your name:")
	fmt.Scan(&name)

	var num1 int
	var num2 int
	fmt.Println("Enter first number")
	fmt.Scan(&num1)
	fmt.Println("Enter Second number")
	fmt.Scan(&num2)

	sum :=num1+ num2

	fmt.Println("Hello ", name)
	fmt.Println( sum)
	fmt.Println("Thank you")
	fmt.Println("Jah beda kam ses tor")

}