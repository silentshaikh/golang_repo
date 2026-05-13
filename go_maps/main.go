package main

import (
	// "crypto/md5"
	
	"fmt"
	// "io"
)

// 01
// type User struct {
// 	name   string
// 	number int
// }

// func getUserMap(names []string, numbers []int) (map[string]User, error) {
// 	userMap := make(map[string]User)
// 	if len(names) != len(numbers) {
// 		return nil, errors.New("Sizes of both list are not same")
// 	}
// 	for i:=0; i<len(names); i++ {
// 		name := names[i]
// 		number := numbers[i]
// 		userMap[name] = User{
// 			name: name,
// 			number: number,
// 		}
// 	}
// 	return userMap,nil
// }
// func main(){
// 	userMap,err := getUserMap([]string{"Tom"},[]int{23,34})
// 	if err != nil{
// 		fmt.Println(err)
// 	}else{

// 		fmt.Println(userMap)
// 	}
// }

// 02
// type User struct {
// 	name   string
// 	number int
// 	isDelete bool
// }

// func deleteIfNecessary(users map[string]User, name string)(deleted bool, err error){
// 	existingUser,ok := users[name]
// 	if !ok{
// 		return false, errors.New("This is not for Delete")
// 	}
// 	if existingUser.isDelete{
// 		delete(users,name)
// 		return true , nil
// 	}
// 	return false, errors.New("This is not for Delete")
// }

// func getUserMap(names []string, numbers []int,isDeletes []bool) (map[string]User, error) {
// 	userMap := make(map[string]User)
// 	if len(names) != len(numbers) {
// 		return nil, errors.New("Sizes of both list are not same")
// 	}
// 	for i:=0; i<len(names); i++ {
// 		name := names[i]
// 		number := numbers[i]
// 		isDelete := isDeletes[i]
// 		userMap[name] = User{
// 			name: name,
// 			number: number,
// 			isDelete: isDelete,
// 		}
// 	}
// 	return userMap,nil
// }

// func main(){
// 	userMap,err := getUserMap([]string{"Tom","Ben"},[]int{23,34},[]bool{true,false})
// 	if err != nil{
// 		fmt.Println(err)
// 	}else{

// 		// fmt.Println(userMap)
// 	 data,err := deleteIfNecessary(userMap,"Ben")
// 	 if err != nil {
// 		fmt.Println(err)
// 	 }else{
// 		fmt.Println(data)
// 	 }
// 	}
// }

// 03
// func getCounts(userIds []string )map[string]int{
// 	counts := make(map[string]int)
// 	for _, userId := range userIds {
// 		count := counts[userId]
// 		count++
// 		counts[userId] = count
// 	}
// 	return counts
// }

// func test(userIds []string, ids []string){
// 	fmt.Printf("Generating counts for %v user IDs...\n", len(userIds))
// 	counts := getCounts(userIds)
// 	for _, k  := range ids{
// 		v := counts[k]
// 		fmt.Printf(" - %s: %d\n", k, v)
// 	}
// 	fmt.Println("=====================================")

// }

// func main(){
// 	userIds := []string{}
// 	for i:=0; i<10000; i++ {
// 		h:= md5.New()
// 		io.WriteString(h,fmt.Sprint(i))
// 		key := fmt.Sprintf("%x",h.Sum(nil))
// 		userIds = append(userIds, key[:2])
// 	} 
// 	test(userIds,[]string{"00","ff","dd"})
// }

// 04

func getNameCounts(names []string) map[string]map[string] int{
	counts := make(map[string]map[string]int)
	for _,name := range names{
		if name == ""{
			continue
		}
		firstChar := rune(name[0]) 
		_,ok := counts[firstChar]
		if !ok{
			counts[firstChar] = make(map[string]int)

		}
		counts[firstChar][name]++


	}
	return counts
}

func test(names []string, initial string, name string){

	// n
	nameCounts := getNameCounts(names)
	count := nameCounts[initial][name]
	fmt.Printf("Count for [%c][%s]: %d\n", initial, name, count)
	fmt.Println("=====================================")
}

func main(){
	test(getNames(50),"M","Matthew")
}

func getNames(length int) []string{
	names := []string{
		"Grant", "Eduardo", "Peter", "Matthew", "Matthew", "Matthew", "Peter", "Peter", "Henry", "Parker", "Parker", "Parker", "Collin", "Hayden", "George", "Bradley", "Mitchell", "Devon", "Ricardo", "Shawn", "Taylor", "Nicolas", "Gregory", "Francisco", "Liam", "Kaleb", "Preston", "Erik", "Alexis", "Owen", "Omar", "Diego", "Dustin", "Corey", "Fernando", "Clayton", "Carter", "Ivan", "Jaden", "Javier", "Alec", "Johnathan", "Scott", "Manuel", "Cristian", "Alan", "Raymond", "Brett", "Max", "Drew", "Andres", "Gage", "Mario", "Dawson", "Dillon", "Cesar", "Wesley", "Levi", "Jakob", "Chandler", "Martin", "Malik", "Edgar", "Sergio", "Trenton", "Josiah", "Nolan", "Marco", "Drew", "Peyton", "Harrison", "Drew", "Hector", "Micah", "Roberto", "Drew", "Brady", "Erick", "Conner", "Jonah", "Casey", "Jayden", "Edwin", "Emmanuel", "Andre", "Phillip", "Brayden", "Landon", "Giovanni", "Bailey", "Ronald", "Braden", "Damian", "Donovan", "Ruben", "Frank", "Gerardo", "Pedro", "Andy", "Chance", "Abraham", "Calvin", "Trey", "Cade", "Donald", "Derrick", "Payton", "Darius", "Enrique", "Keith", "Raul", "Jaylen", "Troy", "Jonathon", "Cory", "Marc", "Eli", "Skyler", "Rafael",
	}
	if length > len(names){
		length = len(names)
	}
	return names[:length]
}