package main

import "fmt"

// 01
// type message interface {
// 	getMessae() string
// }

// func sendMsg(m message){
// 	fmt.Println(m.getMessae())
// }

// type birthdayMsg struct {
// 	name string
// 	date string
// }

// func (b birthdayMsg) getMessae() string {
// 	return fmt.Sprintf("Happy Birthday Dear %s on %s Sep",b.name,b.date)
// }

// func test(m message){
// 	sendMsg(m)

// }

// func main(){
// 	test(birthdayMsg{name:"Tom",date: "13"})
// }

// 02
// type employee interface{
// 	getName() string
// 	getSalary() int
// }

// type contractor struct{
// 	name string
// 	hourlyPay int
// 	hoursPerYear int
// }

// func (c contractor) getName() string{
// 	return c.name
// }
// func (c contractor) getSalary() int{
// 	return c.hourlyPay*c.hoursPerYear
// }

// func test(e employee){
// 	fmt.Println(e.getName(),e.getSalary())
// }

// func main(){
// 	test(contractor{name:"Sam",hourlyPay: 50,hoursPerYear: 100})
// }

// 03

type expence interface{
	cost() float64
}
// type printer interface{
// 	print()
// }
// type email struct{
// 	isSubscribed bool
// 	body string
// }

// func (e email) cost() float64{
// 	if !e.isSubscribed{
// 		return 0.5* float64(len(e.body))
// 	}else{
// 		return 0.1* float64(len(e.body))
// 	}
// }

// func (e email) print() {
// 	fmt.Println("Body : ",e.body)
// }

// func test(e expence, p printer){
// 	fmt.Printf("Printing with Cost $%.2f \n",e.cost())
// 	p.print()

// }

// func main(){
// 	theEmail := email{
// 		isSubscribed: true,
// 		body: "wfuweiufwueifuieuiwfuehfuiwuegfyufjsbdjbvgfuwgefsjdbjfeuf",
// 	}
// 	test(theEmail,theEmail)
// }

// 04

// func getExpenseReport(e expence)(string,float64){
// 	em,ok := e.(email)
// 	if ok{
// 		return em.toAddress, em.cost()
// 	}
// 	s,ok := e.(sms)
// 	if ok{
// 		return s.toPhoneNumber, s.cost()
// 	}
// 	return "" , 0.0
// }

// type email struct{
// 	isSubscribed bool
// 	body string
// 	toAddress string
// }

// type sms struct{
// 	isSubscribed bool
// 	body string
// 	toPhoneNumber string
// }

// func (e email) cost() float64{
// 	if !e.isSubscribed{
// 		return 0.5* float64(len(e.body))
// 	}else{
// 		return 0.1* float64(len(e.body))
// 	}
// }

// func (s sms) cost() float64{
// 	if !s.isSubscribed {
// 		return float64(len(s.body))*.1
// 	}else{
// 		return float64(len(s.body))*.03
// 	}
// }

// func test(e expence,b string){
// 	fmt.Printf("Printing with Cost $%.2f \n",e.cost(),b)
// 	// p.print()

// }

// func main(){
// 	theEmail := email{
// 		isSubscribed: true,
// 		body: "wfuweiufwueifuieuiwfuehfuiwuegfyufjsbdjbvgfuwgefsjdbjfeuf",
// 		toAddress: "abc@gmail.com",
// 	}
// 	test(theEmail,theEmail.toAddress)

// 	theSms := sms{
// 		isSubscribed: true,
// 		body: "wfuweiufwueifuieuiwfuehfuiwuegfyufjsbdjbvgfuwgefsjdbjfeuf",
// 		toPhoneNumber: "9372983782378",
// 	}
// 	test(theSms,theSms.toPhoneNumber)
// }


// 05
func getExpenseReport(e expence)(string,float64){
	switch v:= e.(type) {
	case email:
		return v.toAddress, v.cost()
	case sms:
		return v.toPhoneNumber, v.cost()
	default :
		return "",0.0
		
	}
}

type email struct{
	isSubscribed bool
	body string
	toAddress string
}

type sms struct{
	isSubscribed bool
	body string
	toPhoneNumber string
}

func (e email) cost() float64{
	if !e.isSubscribed{
		return 0.5* float64(len(e.body))
	}else{
		return 0.1* float64(len(e.body))
	}
}

func (s sms) cost() float64{
	if !s.isSubscribed {
		return float64(len(s.body))*.1
	}else{
		return float64(len(s.body))*.03
	}
}

func test(e expence,b string){
	fmt.Printf("Printing with Cost $%.2f \n",e.cost(),b)
	// p.print()

}

func main(){
	theEmail := email{
		isSubscribed: true,
		body: "wfuweiufwueifuieuiwfuehfuiwuegfyufjsbdjbvgfuwgefsjdbjfeuf",
		toAddress: "abc@gmail.com",
	}
	test(theEmail,theEmail.toAddress)

	theSms := sms{
		isSubscribed: true,
		body: "wfuweiufwueifuieuiwfuehfuiwuegfyufjsbdjbvgfuwgefsjdbjfeuf",
		toPhoneNumber: "9372983782378",
	}
	test(theSms,theSms.toPhoneNumber)
}