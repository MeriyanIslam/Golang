package main

import "fmt"

func main(){
	var age int
    fmt.Scan(&age)
	if age>=18 {
		fmt.Println("get married")
	} else if age <=18 {
		fmt.Println("go for study")
	} else {
		fmt.Println("you are just teeanger")
	}
}