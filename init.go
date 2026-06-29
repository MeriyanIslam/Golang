package main

import "fmt"
var a= 20
func main(){
	fmt.Println("Hello I am main function")
	fmt.Println(a)
}

func init(){
	fmt.Println(a)
	fmt.Println("I am the first function that executed first")
	a=0
}