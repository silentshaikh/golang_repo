package main

import (
	"fmt"
	// "math/rand"
	"time"
)

// func sendEmail(msg string) {
// 	go func() {
// 		time.Sleep(time.Millisecond*250)
// 		fmt.Printf("Email received: '%s'\n", msg)
// 	}()
// 		fmt.Printf("Email sent: '%s'\n", msg)
// }

// func test(msg string){
// 	sendEmail(msg)
// 	time.Sleep(time.Millisecond*500)
// 	fmt.Println("========================")
// }

// func main(){
// 	test("Hello there Stacy!")
// 	test("Hi there John!")
// 	test("Hey there Jane!")
// }

// 02
// type email struct {
// 	body string
// 	date time.Time
// }
// func filterOldEmail(emails []email){
// 	isOldChain := make(chan bool)
// 	go func(){
// 		for _,e := range emails{
// 		if e.date.Before(time.Date(2020, 0, 0, 0, 0, 0, 0, time.UTC)){
// 			isOldChain <- true
// 			continue
// 		}
// 		isOldChain <- false

// 	}
// 	}()
// 	isOld := <-isOldChain
// 	fmt.Println("email 1 is old:", isOld)
// 	isOld = <- isOldChain
// 	fmt.Println("email 2 is old:", isOld)
// 	isOld = <- isOldChain
// 	fmt.Println("email 3 is old:", isOld)
// }

// func test(emais []email){
// 	filterOldEmail(emais)
// }

// func main() {
// 	test([]email{
// 		{
// 			body: "Are you going to make it?",
// 			date: time.Date(2019, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "I need a break",
// 			date: time.Date(2021, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "What were you thinking?",
// 			date: time.Date(2022, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 	})
// 	test([]email{
// 		{
// 			body: "Yo are you okay?",
// 			date: time.Date(2018, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "Have you heard of that website Boot.dev?",
// 			date: time.Date(2017, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "It's awesome honestly.",
// 			date: time.Date(2016, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 	})
// 	test([]email{
// 		{
// 			body: "Today is the day!",
// 			date: time.Date(2019, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "What do you want for lunch?",
// 			date: time.Date(2021, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "Why are you the way that you are?",
// 			date: time.Date(2022, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 	})
// 	test([]email{
// 		{
// 			body: "Did we do it?",
// 			date: time.Date(2019, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "Letsa Go!",
// 			date: time.Date(2021, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 		{
// 			body: "Okay...?",
// 			date: time.Date(2022, 0, 0, 0, 0, 0, 0, time.UTC),
// 		},
// 	})
// }

// 03

// func waitForDbs(numDbs int,dbChain chan struct{}){
// 	for i:=0;i<numDbs; i++ {
// 		<-dbChain
// 	}
// }

// func test(numDbs int){
// 	dbChain := getDatabasesChannel(numDbs)
// 	fmt.Printf("Waiting for %v databases...\n", numDbs)
// 	waitForDbs(numDbs, dbChain)
// 	time.Sleep(time.Millisecond * 10) // ensure the last print statement happens
// 	fmt.Println("All databases are online!")
// 	fmt.Println("=====================================")

// }

// func main(){
// 	test(3)
// 	test(4)
// 	test(5)
// }

// func getDatabasesChannel(numDbs int) chan struct{} {
// 	ch := make(chan struct{})
// 	go func(){
// 		for i:=0; i<numDbs; i++ {
// 			ch <- struct{}{}
// 			fmt.Printf("Database %v is online\n", i+1)
// 		}
// 	}()
// 		return ch
// }

// 04

// func addEmailsToQueue(emails []string)chan string{
// 	emailsToSend := make(chan string,len(emails))
// 	for _,email :=range emails{
// 		emailsToSend <- email
// 	}
// 	return emailsToSend
// }

// func sendEmails(batchSize int,ch chan string){
// 	for i:=0; i<batchSize; i++ {
// 		email := <-ch
// 		fmt.Println("Sending Email",email)
// 	}

// }

// func test(emails ...string) {
// 	fmt.Printf("Adding %v emails to queue...\n", len(emails))
// 	ch := addEmailsToQueue(emails)
// 	fmt.Println("Sending emails...")
// 	sendEmails(len(emails), ch)
// 	fmt.Println("==========================================")
// }

// func main() {
// 	test("Hello John, tell Kathy I said hi", "Whazzup bruther")
// 	test("I find that hard to believe.", "When? I don't know if I can", "What time are you thinking?")
// 	test("She says hi!", "Yeah its tomorrow. So we're good.", "Cool see you then!", "Bye!")
// }

// 05

// func countReports(numSentCh chan int)int{
// 	total := 0
// 	for{
// 		numSent,ok := <-numSentCh
// 		if !ok{
// 			break
// 		}
// 		total += numSent

// 	}
// 	return total
// }

// func test(numBatches int) {
// 	numSentCh := make(chan int)
// 	go sendReports(numBatches, numSentCh)

// 	fmt.Println("Start counting...")
// 	numReports := countReports(numSentCh)
// 	fmt.Printf("%v reports sent!\n", numReports)
// 	fmt.Println("========================")
// }

// func main() {
// 	test(3)
// 	test(4)
// 	test(5)
// 	test(6)
// }

// func sendReports(numBatches int, ch chan int) {
// 	for i := 0; i < numBatches; i++ {
// 		numReports := i*23 + 32%17
// 		ch <- numReports
// 		fmt.Printf("Sent batch of %v reports\n", numReports)
// 		time.Sleep(time.Millisecond * 100)
// 	}
// 	close(ch)
// }

// 06

// func concurrrentFib(n int) {
// 	cchInts := make(chan int)
// 	go func(){
// 		fibonacci(n,cchInts)
// 	}()
// 	for v := range cchInts{
// 		fmt.Println(v)
// 	}
// }

// func test(n int) {
// 	fmt.Printf("Printing %v numbers...\n", n)
// 	concurrrentFib(n)
// 	fmt.Println("==============================")
// }

// func main() {
// 	test(10)
// 	test(5)
// 	test(20)
// 	test(13)
// }

// func fibonacci(n int, ch chan int) {
// 	x, y := 0, 1
// 	for i := 0; i < n; i++ {
// 		ch <- x
// 		x, y = y, x+y
// 		time.Sleep(time.Millisecond * 10)
// 	}
// 	close(ch)
// }

// 07

// func logMessages(chEmails, chSms chan string) {
// 	for{
// 		select{
// 		case email,ok := <-chEmails:
// 			if !ok{
// 				return
// 			}
// 			logEmail(email)
// 		case sms,ok := <-chSms:
// 			if !ok{
// 				return
// 			}
// 			logSms(sms)
// 		}
// 	}
// }

// func logSms(sms string) {
// 	fmt.Println("SMS:", sms)
// }

// func logEmail(email string) {
// 	fmt.Println("Email:", email)
// }

// func test(sms []string, emails []string) {
// 	fmt.Println("Starting...")

// 	chSms, chEmails := sendToLogger(sms, emails)

// 	logMessages(chEmails, chSms)
// 	fmt.Println("===============================")
// }

// func main() {
// 	rand.Seed(0)
// 	test(
// 		[]string{
// 			"hi friend",
// 			"What's going on?",
// 			"Welcome to the business",
// 			"I'll pay you to be my friend",
// 		},
// 		[]string{
// 			"Will you make your appointment?",
// 			"Let's be friends",
// 			"What are you doing?",
// 			"I can't believe you've done this.",
// 		},
// 	)
// 	test(
// 		[]string{
// 			"this song slaps hard",
// 			"yooo hoooo",
// 			"i'm a big fan",
// 		},
// 		[]string{
// 			"What do you think of this song?",
// 			"I hate this band",
// 			"Can you believe this song?",
// 		},
// 	)
// }

// func sendToLogger(sms, emails []string) (chSms, chEmails chan string) {
// 	chSms = make(chan string)
// 	chEmails = make(chan string)
// 	go func() {
// 		for i := 0; i < len(sms) && i < len(emails); i++ {
// 			done := make(chan struct{})
// 			s := sms[i]
// 			e := emails[i]
// 			t1 := time.Millisecond * time.Duration(rand.Intn(1000))
// 			t2 := time.Millisecond * time.Duration(rand.Intn(1000))
// 			go func() {
// 				time.Sleep(t1)
// 				chSms <- s
// 				done <- struct{}{}
// 			}()
// 			go func() {
// 				time.Sleep(t2)
// 				chEmails <- e
// 				done <- struct{}{}
// 			}()
// 			<-done
// 			<-done
// 			time.Sleep(10 * time.Millisecond)
// 		}
// 		close(chSms)
// 		close(chEmails)
// 	}()
// 	return chSms, chEmails
// }

// 08

func saveBackups(snapshotTicker, saveAfter <-chan time.Time) {
	for{
		select{
		case <- snapshotTicker:
			takeSnapshot()
		case <- saveAfter:
			saveSnapshot()
			return
		default:
			waitForData()
			time.Sleep(time.Millisecond*500)	
		}
	}
}

func takeSnapshot() {
	fmt.Println("Taking a backup snapshot...")
}

func saveSnapshot() {
	fmt.Println("All backups saved!")
}

func waitForData() {
	fmt.Println("Nothing to do, waiting...")
}

func test() {
	snapshotTicker := time.Tick(800 * time.Millisecond)
	saveAfter := time.After(2800 * time.Millisecond)
	saveBackups(snapshotTicker, saveAfter)
	fmt.Println("===========================")
}

func main() {
	test()
}