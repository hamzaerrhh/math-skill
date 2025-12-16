package main

import (
	"fmt"
	"math"
	"math_skill/helper"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
fmt.Println("error")
return 
	}

content,err:=	os.ReadFile(os.Args[1])
if err!=nil{
	return
}
if(len(content)<1){
	return 
}

data:=strings.Split(string(content),"\n")
numbers:=[]int{}
for _,line:=range data{
		line = strings.TrimSpace(line) // 🔥 removes \r, spaces, tabs

number,err:=strconv.Atoi(line)
if err!=nil {
	fmt.Println("error a line is not well num",err,line)
	return
}
numbers=append(numbers, number)

}

//mean  
average:=helper.Average(numbers)
fmt.Println("Average:",average)
//median
median:=helper.Median(numbers)
fmt.Println("Median:",median)
//variance
variance:=helper.Variance(numbers,average)
fmt.Println("Variance:",variance)
stdDev:=math.Sqrt(float64(variance))
fmt.Println("Standard Deviation:",int(stdDev))



}