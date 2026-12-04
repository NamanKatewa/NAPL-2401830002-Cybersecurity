package main

import "fmt"

func main() {
	var n int
	fmt.Print("Enter no of elements: ")
	fmt.Scan(&n)

	nums := make([]int, n)
	fmt.Printf("Enter %d integers: ", n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Println("Original:", nums)

	for i, j := 0, len(nums)-1; i < j; i, j = i+1, j-1 {
		nums[i], nums[j] = nums[j], nums[i]
	}
	fmt.Println("Reverse:", nums)
	sum := 0
	for _, x := range nums {
		sum += x
	}

	var avg float64
	if n > 0 {
		avg = float64(sum) / float64(n)
	}
	fmt.Printf("Sum: %d\n", sum)
	fmt.Printf("Average: %.2f\n", avg)

	count := map[string]int{"even": 0, "odd": 0}
	for _, x := range nums {
		if x%2 == 0 {
			count["even"]++
		} else {
			count["odd"]++
		}
	}
	fmt.Println("Even:", count["even"])
	fmt.Println("Odd:", count["odd"])
}
