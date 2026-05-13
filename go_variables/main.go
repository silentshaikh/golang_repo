package main

import (
	"fmt"
)

// func main() {
// 	// fmt.Println("Let's Golang")

// 	var theName string = "Tom"
// 	var age int
// 	age = 45
// 	var college string
// 	skill := "Full Stack Developer & AI Agent Developer"
// 	fmt.Println(theName, age,college,skill)
// }

// Assignments

// 01
// func main() {
// 	congrats := "Happy Birthday"
// 	fmt.Println((congrats))
// }

// 02
// func main(){
// 	penniesPerText := 0.2
// 	fmt.Printf("The Type of Penny Per Text is %T\n",penniesPerText) 
// }

// 03
// func main(){
// 	studentName,studentAge := "Tom", 10
// 	fmt.Println(studentName,studentAge)
// }

// 04
// func main(){
// 	accountAge :=2.4
// 	accountAgeInt := int(accountAge)
// 	fmt.Println("Account has existed for",accountAgeInt, "years")
// }

// 05
// func main(){
// 	const thePi = 3.14
// 	thePi = 3.15
// 	fmt.Println(thePi)

// }

// 06
// func main(){
// 	const secs = 60
// 	const mins = 60
// 	const productThem = secs * mins
// 	fmt.Println(productThem)
// }

// 07
// func main(){
// 	const name = "Lorem"
// 	const rate = 60
// 	msg := fmt.Sprintf("Hi %s your open rate is %d percent",name,rate)
// 	fmt.Println(msg)
// }

// 08
func main(){
	x := 6
	y := 12
	if x ==y {
		fmt.Println(x,"==",y)
	}else if x != y{
		fmt.Println(x,"!=",y)
	}else if x > y{
		fmt.Println(x,">",y)
	}else if x < y{
		fmt.Println(x,"<",y)
	}else if x >= y{
		fmt.Println(x,">=",y)
	}else if x <=y{
		fmt.Println(x,"<=",y)
	}else{
		fmt.Println("Nothing")
	}
}