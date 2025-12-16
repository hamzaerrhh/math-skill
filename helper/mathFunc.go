package helper

func Average(numbers []int) int {
	n := len(numbers)
	s := 0
	for _, v := range numbers {
		s += v
	}
	return s / n
}
func Median(number []int) int {
	n := len(number)
	if n%2 == 0 {
		return (number[n/2] + number[n/2+1]) / 2
	}
	return number[n/2+1]

}

func Variance(numbers []int, mean int) int {
	n := len(numbers)

	s := 0
	for _, v := range numbers {
		res:=v-mean
		s += res*res

	}
	return (s / n)

}
