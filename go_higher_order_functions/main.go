package main

import (
	// "errors"
	"fmt"
	// "sort"
)

// 01
// func getFormattedMsgs(messages []string, formatter func(string) string) []string {
// 	formatedMsg := []string{}
// 	for _, msg := range messages {
// 		formatedMsg = append(formatedMsg, formatter(msg))
// 	}
// 	return formatedMsg
// }

// func addSignature(msd string) string {
// 	return msd + "Kind Regrads"
// }

// func addGreetings(msg string) string {
// 	return "Hello !" + msg
// }

// func test(messages []string, formatter func(string) string) {
// 	defer fmt.Println("====================================")
// 	formatedMsg := getFormattedMsgs(messages,formatter)
// 	if len(formatedMsg) != len(messages){
// 		fmt.Println("The number of messages returned is incorrect.")
// 		return
// 	}
// 	for i,msg := range messages{
// 		formated := formatedMsg[i]
// 		fmt.Printf(" * %s -> %s\n", msg, formated)
// 	}

// }
// func main(){
// 	test([]string{
// 		"Thanks for getting back to me.",
// 		"Great to see you again.",
// 		"I would love to hang out this weekend.",
// 		"Got any hot stock tips?",
// 	},addSignature)
// 		test([]string{
// 		"Thanks for getting back to me.",
// 		"Great to see you again.",
// 		"I would love to hang out this weekend.",
// 		"Got any hot stock tips?",
// 	}, addGreetings)
// }

// 02
// func getLogger(formatter func(string,string)string)func(string,string){
// 	return func (a string, b string)  {
// 		fmt.Println(formatter(a,b))
// 	}

// }

// func test(first string, err []error,formatter func(string,string)string){
// 	defer fmt.Println("====================================")
// 	logger := getLogger(formatter)
// 	fmt.Println("Logs:")
// 	for _,error := range err{
// 		logger(first,error.Error())
// 	}
// }

// func colonDeLimit(first,second string) string{
// 	return first+":"+second
// }

// func commaDeLimit(first,second string)string{
// 	return first+","+second
// }

// func main(){
// 	dbErrors := []error{
// 		errors.New("out of memory"),
// 		errors.New("cpu is pegged"),
// 		errors.New("networking issue"),
// 		errors.New("invalid syntax"),
// 	}
// 	test("Errors on database server",dbErrors,colonDeLimit)

// 	mailErrors := []error{
// 		errors.New("email too large"),
// 		errors.New("non alphanumeric symbols found"),
// 	}
// 	test("Error on mail Server",mailErrors,commaDeLimit)
// }

// 03

// type User struct {
// 	name   string
// 	number int
// 	admin  bool
// }

// const (
// 	logDeleted  = "user deleted"
// 	logNotFound = "user not found"
// 	logAdmin    = "admin deleted"
// )

// func logAndDelete(users map[string]User,name string)(log string){
// 	user , ok := users[name]
// 	defer delete(users,name)
// 	if !ok{
// 		// delete(users,name)
// 		return logNotFound
// 	}
// 	if user.admin{
// 		return logAdmin
// 	}
// 	return logDeleted
// }

// func test(users map[string]User, name string){
// 	fmt.Printf("Attempting to delete %s...\n", name)
// 	defer fmt.Println("====================================")
// 	log := logAndDelete(users,name)
// 	fmt.Println("Log:", log)
// }

// func main(){
// 	users := map[string]User{
// 		"john": {
// 			name:   "john",
// 			number: 18965554631,
// 			admin:  true,
// 		},
// 		"elon": {
// 			name:   "elon",
// 			number: 19875556452,
// 			admin:  true,
// 		},
// 		"breanna": {
// 			name:   "breanna",
// 			number: 98575554231,
// 			admin:  false,
// 		},
// 		"kade": {
// 			name:   "kade",
// 			number: 10765557221,
// 			admin:  false,
// 		},
// 	}

// 	fmt.Println("Initial users:")
// 	usersSorted := []string{}
// 	for name := range users {
// 		usersSorted = append(usersSorted, name)
// 	}
// 	sort.Strings(usersSorted)
// 	for _, name := range usersSorted {
// 		fmt.Println(" -", name)
// 	}
// 	fmt.Println("====================================")

// 	test(users, "john")
// 	test(users, "santa")
// 	test(users, "kade")

// 	fmt.Println("Final users:")
// 	usersSorted = []string{}
// 	for name := range users {
// 		usersSorted = append(usersSorted, name)
// 	}
// 	sort.Strings(usersSorted)
// 	for _, name := range usersSorted {
// 		fmt.Println(" -", name)
// 	}
// 	fmt.Println("====================================")
// }

// 04
// func adder() func(int) int {
// 	sum :=0
// 	return func(x int) int{
// 		sum += x
// 		return sum
// 	}
// }

// type emailBill struct {
// 	costInPennies int
// }
// func test(bills []emailBill){
// 	defer fmt.Println("====================================")
// 	countAdder,costAdder := adder(),adder()
// 	for _,bill := range bills{
// 		fmt.Printf("You've sent %d emails and it has cost you %d cents\n", countAdder(1), costAdder(bill.costInPennies))
// 	}
// }


// func main(){
// 	test([]emailBill{
// 		{45},
// 		{32},
// 		{43},
// 		{12},
// 		{34},
// 		{54},
// 	})
// }

// 05

func printReports(messages []string){
	for _, msg := range messages{
		printCostReport(func(msg string) int{
			return len(msg)*2
		},msg)
	}
}

func test(messages []string){
	defer fmt.Println("----------------------------------------")
	printReports(messages)
}

func main(){
	test([]string{
		"Here's Johnny!",
		"Go ahead, make my day",
		"You had me at hello",
		"There's no place like home",
	})

	test([]string{
		"Hello, my name is Inigo Montoya. You killed my father. Prepare to die.",
		"May the Force be with you.",
		"Show me the money!",
		"Go ahead, make my day.",
	})
}

func printCostReport(costCalculator func(string) int, message string){
	cost := costCalculator(message)
	fmt.Printf(`Message: "%s" Cost: %v cents`, message, cost)
	fmt.Println()
}