package main

import (
	"fmt"
	"os"
	"strconv"
)

func main () {
	if len(os.Args) != 4 {
		fmt.Println("Error: Invalid Argument, Rewrite as")
		fmt.Println("./project_name <number1> operator <number2>")
		os.Exit(1)
	}

	num1Str := os.Args[1]
	operator := os.Args[2]
	num2Str := os.Args[3]

	num1, err1 := strconv.ParseFloat(num1Str, 64)
	num2, err2 := strconv.ParseFloat(num2Str, 64)

	if err1 != nil || err2 != nil {
		fmt.Println("Error: Invalid value, please enter a number")
		os.Exit(1)
	}

	var result float64

	switch operator {
	case "+":
		result = num1 + num2
		fmt.Printf("%.2f + %.2f = %.2f", num1, num2, result)
	case "-":
		result = num1 - num2
		fmt.Printf("%.2f - %.2f = %.2f", num1, num2, result)
	case "*":
		result = num1 * num2
		fmt.Printf("%.2f * %.2f = %.2f", num1, num2, result)
	case "/":
		if num2 == 0 {
			fmt.Println("Error: Cannot Divide by Zero")
			os.Exit(1)
		}
		result = num1 / num2
		fmt.Printf("%.2f / %.2f = %.2f", num1, num2, result)
	default:
		fmt.Println("Invalid Operator")
		os.Exit(1)
	}

}