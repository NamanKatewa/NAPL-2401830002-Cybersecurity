package main

import (
	"fmt"
	"math"
	"strings"
)

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero is not allowed")
	}
	return a / b, nil
}

func SafeSqrt(n float64) (float64, error) {
	if n < 0 {
		return 0, fmt.Errorf("cannot compute square root of negative number %.2f", n)
	}
	return math.Sqrt(n), nil
}

func ValidateName(s string) (string, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return "", fmt.Errorf("name cannot be empty")
	}
	return trimmed, nil
}

func main() {
	fmt.Println("=== Go Error Handling Demonstration ===")

	if res, err := Divide(10, 2); err != nil {
		fmt.Println("Divide(10, 2) Error:", err)
	} else {
		fmt.Printf("Divide(10, 2) = %.2f\n", res)
	}

	if res, err := Divide(10, 0); err != nil {
		fmt.Println("Divide(10, 0) Error:", err)
	} else {
		fmt.Printf("Divide(10, 0) = %.2f\n", res)
	}

	if res, err := SafeSqrt(25); err != nil {
		fmt.Println("SafeSqrt(25) Error:", err)
	} else {
		fmt.Printf("SafeSqrt(25) = %.2f\n", res)
	}

	if res, err := SafeSqrt(-4); err != nil {
		fmt.Println("SafeSqrt(-4) Error:", err)
	} else {
		fmt.Printf("SafeSqrt(-4) = %.2f\n", res)
	}

	if res, err := ValidateName("Naman"); err != nil {
		fmt.Println("ValidateName('Naman') Error:", err)
	} else {
		fmt.Printf("ValidateName('Naman') = %q\n", res)
	}

	if res, err := ValidateName("   "); err != nil {
		fmt.Println("ValidateName('   ') Error:", err)
	} else {
		fmt.Printf("ValidateName('   ') = %q\n", res)
	}
}
