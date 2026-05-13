package main

import "fmt"

// 01
// func sendMsg(name string, doneAt int) {
// 	theMsg := [4]string{"Hey Lorem! ", "Hey Ipsum!", "Hey Dudue !", "hey Ben !"}
// 	fmt.Printf("### Sending To %s ###\n",name)
// 	fmt.Println("-----------------------------------")
// 	for i := 0; i < len(theMsg); i++ {
// 		fmt.Printf("The Messages -> %s\n",theMsg[i])
// 		if i == doneAt {
// 			fmt.Println("They Respond")
// 			break
// 		}
// 		if i == len(theMsg)-1{
// 			fmt.Println("Complete Failure")
// 		}
// 	}
// }

// func main(){
// 	sendMsg("Tom",0)
// 	sendMsg("Ben",1)
// }

// 02
// func main(){
// 	makeArr := make([]int,10) 
// 	for i:=0; i<10; i++ {
// 		makeArr[i] = i+1 
// 	}
// 	fmt.Println(makeArr)
// }

// 03
// type cost struct{
// 	day int
// 	value float64
// }

// func getCostByDay(costs []cost)[]float64{
// 	costsByDay := []float64{}
// 	for i:=0; i<len(costs); i++ {
// 		cost := costs[i]
// 		for cost.day >=len(costsByDay) {
// 			costsByDay = append(costsByDay, 0.0)
// 		}
// 		costsByDay[cost.day] += cost.value

// 	}
// 	return costsByDay

// }

// func main(){
// 	costList :=getCostByDay([]cost{
// 		{0, 1.0},
// 		{1, 2.0},
// 		{1, 3.1},
// 		{2, 2.5},
// 		{3, 3.6},
// 		{3, 2.7},
// 		{4, 3.34},
// 	})
// 	fmt.Println(costList)
// }

// 04
// func createMatrix(rows,cols int)[][]int {
// 	matrix := make([][]int,0)
// 	for i:=0; i<rows; i++ {
// 		row := make([]int,0)
// 		for j:=0; j<cols; j++ {
// 			row = append(row, i*j)
// 		}
// 		matrix = append(matrix, row)
// 	}
// 	return matrix
// }

// func test(rows,cols int){
// 	matrixSlice := createMatrix(9,9)
// 	// fmt.Println(matrixSlice)
// 	for i:=0; i< len(matrixSlice); i++ {
// 		fmt.Println(matrixSlice[i])
// 	}

// }

// func main(){
// 	test(3,3)
// }


func findBadWord(badWords,words []string){
	for i bw := range badbadWords{
		for _ , w := range words{
			if bw == w{
				return i
			}
		}
	}
	return -1
}