package main

import (
	"errors"
	"fmt"
)

// 01
// func sendSmsToCouple(msgToCust,msgToSpouse string)(float64,error){
// 	contForCustomer,err := sendSms(msgToCust)
// 	if err != nil {
// 		return 0.0 , err
// 	}
// 	costForSpouse,err :=sendSms(msgToCust)
// 	if err != nil {
// 		return 0.0,err
// 	}
// 	return contForCustomer + costForSpouse,nil

// }

// func sendSms(msg string)(float64,error){
// 	const maxTextLength = 25
// 	costPerChar := .0002
// 	if(len(msg) > maxTextLength){
// 		return 0.0 ,fmt.Errorf("Can't set erros over %s character",maxTextLength)
// 	}
// 	return costPerChar * float64(len(msg)),nil

// }

// func test(msgToCust,msgToSpouse string){
// 	totalCost,err := sendSmsToCouple(msgToCust,msgToSpouse)
// 	if err != nil {
// 		fmt.Println("Error :",err)
// 		return
// 	}

// 	fmt.Printf("Total Cost $%.4f\n",totalCost)
// }

// func main(){
// 	test("wihewiehfuweiohwioefhiwh","wwuhfuwheuwh")
// }

// 02
// func getErrorSmsString(cost float64,recepent string) string{
// 	return fmt.Sprintf("SMS that costs $%.2f to be sent to %s can not be sent",cost,recepent)
// }

// func test(cost float64, recipent string) {
// 	s := getErrorSmsString(cost,recipent)
// 	fmt.Println(s)
// }

// func main(){
// 	test(1.4,"eiwjeiwjiej")
// 	test(1.5,"eiwjeiwjiej")
// 	test(1.6,"eiwjeiwjiej")
// 	test(1.7,"eiwjeiwjiej")
// }

// 03
// type divideError struct{
// 	dividend float64
// }

// func (d divideError) Error() string{
// 	return fmt.Sprintf("Can not divide %v by zero",d.dividend)
// }

// func divide(dividend,divisor float64) (float64,error){
// 	if divisor == 0 {
// 		return 0, divideError{dividend:dividend}
// 	}
// 	return dividend/divisor, nil
// }
// func test(dividend,divisor float64){
// 	// defer
// 	fmt.Printf("Dividing %.2f by %.2f ...\n",dividend,divisor)
// 	quotient,err := divide(dividend,divisor)
// 	if err != nil{
// 		fmt.Println(err)
// 		return
// 	}
// 	fmt.Printf("Quotient: %.2f\n",quotient)

// }

// func main(){
// 	test(10,0)
// 	test(7,5)
// }

// 04

func divide(dividend,divisor float64) (float64,error){
	if divisor == 0 {
		return 0, errors.New("Cannot divide by  Zero")
	}
	return dividend/divisor, nil
}
func test(dividend,divisor float64){
	// defer 
	fmt.Printf("Dividing %.2f by %.2f ...\n",dividend,divisor)
	quotient,err := divide(dividend,divisor)
	if err != nil{
		fmt.Println(err)
		return
	}
	fmt.Printf("Quotient: %.2f\n",quotient)
	
}

func main(){
	test(10,0)
	test(7,5)
}