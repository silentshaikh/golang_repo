package main

import (
	"errors"
	"fmt"
)

// 01
// func concatTwoWord(strOne string, strTwo string) string {
// 	return strOne + strTwo
// }

// func main() {
// 	fmt.Println(concatTwoWord("Hello"," World"))
// }

// 02
// func multipleArgs(num1, num2 int)int {
// 	return num1+num2
// }
// func main(){
// 	fmt.Println(multipleArgs(5,5))
// }

// 03
// func main(){
// 	sendSoFar := 430
// 	const sendToAdd  = 30
// 	incrementVarible(sendSoFar,sendToAdd)
// 	fmt.Println("sendSoFar is never update",sendSoFar)
// }

// func incrementVarible(sendSoFar,sendsToAdd int) {
// 	sendSoFar = sendSoFar + sendsToAdd
// }

// 04
// func main(){
// 	x,_ := multipleReturn(5,6)
// 	fmt.Println(x)
// }

// func multipleReturn(x,y int)(int,int){
// 	return 3,4
// }

// 05
// func main(){
// 	x,y,z := implicitReturn(5)
// 	fmt.Println(x,y,z)
// }

// func implicitReturn(age int)(x int, y int, z int){
// 	x = 4
// 	y = 5
// 	z = 6
// 	if x > 4 {
// 		x = 6
// 	}else{
// 		x = x
// 	}
// 	if y > 5 {
// 		y = 7
// 	}else{
// 		 y = y
// 	}
// 	if z > 6 {
// 		z = 8
// 	}else{
// 		 z =z
// 	}
// 	return
// }

// 06

func main(){
	data,err := divide(20,5)
	fmt.Println(data,err)
}

func divide(dividend,divisor int)(int,error){
	if divisor==0{
		return 0, errors.New("Cna't divide by zero")
	}
	return dividend/divisor,nil
}
