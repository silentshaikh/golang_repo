package main

import "fmt"

// 01
// type MessageToSend struct {
// 	message   string
// 	sender    User
// 	recipient User
// }
// type User struct {
// 	name   string
// 	number int
// }

// func main() {
// 	fmt.Println("First Print")
// 	returnValue :=sendMsg(MessageToSend{
// 		message:   "hello",
// 		sender:    User{name: "Tom", number: 234232},
// 		recipient: User{name: "Gwen", number: 8968677},
// 	});
// 	fmt.Println(returnValue)

// 	fmt.Println("Second Print")
// 	returnValue =sendMsg(MessageToSend{
// 		message:   "",
// 		sender:    User{name: "Tom", number: 234232},
// 		recipient: User{name: "Gwen", number: 8968677},
// 	});
// 	fmt.Println(returnValue)
// }

// func sendMsg(messages MessageToSend) bool {
// 	if messages.message != "" && messages.sender.name != "" && messages.sender.number != 0 && messages.recipient.name != "" && messages.recipient.number != 0 {
// 		return true
// 	}
// 	return false
// }

// 02

// func main(){
// 	car := struct {
// 	brand string;
// 	model string;
// 	}{
// 	brand:"Tesla",
// 	model: "Model X",
// 	}
// 	fmt.Println(car)
// }

// 03

// type MessageToSend struct {
// 	message   string
// 	User
	
// }
// type User struct {
// 	name   string
// 	number int
// }

// func main(){
// 	theObj := MessageToSend{
// 		message: "Hello",
// 		User: User{name:"Ben",number: 6456454},
// 	}
// 	fmt.Println(theObj.name)
// }

// 04
type MessageToSend struct {
	message   string
	User
	
}
type User struct {
	name   string
	number int
}
func (m MessageToSend) getUser() string{
	return m.message
}

func main(){
	theObj := MessageToSend{
		message: "Hello",
		User: User{name:"Ben",number: 6456454},
	}
	fmt.Println(theObj.getUser())
}