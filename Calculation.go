package main

import "fmt"

func Sum(a int, b int) int {
	return a + b
}

func Multiply(a int, b int) int {
	return a * b
}

func Divide(a int, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func Subtract(a int, b int) int {
	return a - b
}
