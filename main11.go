package main

import "fmt"

func add (a , b int){ // parameter => a,b
	c:=a+b
	fmt.Println(c)
}

func main(){
	add(2,5)  //Arg =>2,5 
}