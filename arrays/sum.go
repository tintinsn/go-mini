package main

// Sum calculates the total from an array of numbers.
func Sum(numbers []int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

// Sum calculates the totals of the tails of each slice.
func SumAllTails(numberToSum ...[]int) []int {
	var sums []int
	for _, number := range numberToSum {
		if len(number) == 0 {
			sums = append(sums, 0)
		} else {
			tail := number[1:]
			sums = append(sums, Sum(tail))
		}
	}

	return sums
}
