package main

// Sum calculates the total from an array of numbers.
func Sum(numbers []int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

func SumAll(numberToSum ...[]int) []int {
	lengthOfNumbers := len(numberToSum)
	sums := make([]int, lengthOfNumbers)

	for i, numbers := range numberToSum {
		sums[i] = Sum(numbers)
	}
	return sums
}
