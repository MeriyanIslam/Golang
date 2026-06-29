package main

import "fmt"

type User struct{
	Name string
	Age int
}


type random struct{
	name string //member variable or property
	number int
}

func userdetais( usr random){
	fmt.Println(usr.name)
	fmt.Println(usr.number)



}

func(usr User) userprintdetails(){
	fmt.Println(usr.Age)
}
func main(){
	

	var b User

	b = User{ //instantiate
		Age : 20,
	}

	var user2 random

	user2 = random{
		name :"Rupom",
		number :1741450354,
	}

	userdetais(user2)
	fmt.Println(b.Age)
	b.userprintdetails()
	
}