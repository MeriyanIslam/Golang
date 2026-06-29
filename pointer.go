package main
import "fmt"

func print(numbers *[4]int){
	fmt.Println(numbers)
}
func main(){
	// x:= 20

	// fmt.Println(x)
	// p := &x

	// *p = 30
	// fmt.Println(p) // & Address
	// fmt.Println(*p)


	array:= [4]int{1,3,4,4}

	print(&array)
}