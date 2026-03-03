package main

import (
	"app/bigint"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter first number: ")
	input1, _ := reader.ReadString('\n')
	input1 = strings.TrimSpace(input1)

	fmt.Print("Enter operation (+, -, *, /): ")
	op, _ := reader.ReadString('\n')
	op = strings.TrimSpace(op)

	fmt.Print("Enter second number: ")
	input2, _ := reader.ReadString('\n')
	input2 = strings.TrimSpace(input2)

	a, err := bigint.NewInt(input1)
	if err != nil {
		fmt.Println("Invalid first number:", err)
		return
	}

	b, err := bigint.NewInt(input2)
	if err != nil {
		fmt.Println("Invalid second number:", err)
		return
	}

	switch op {
	case "+":
		fmt.Println(bigint.Add(a, b).Value)
	case "-":
		fmt.Println(bigint.Sub(a, b).Value)
	case "*":
		fmt.Println(bigint.Multiply(a, b).Value)
	case "/":
		fmt.Println(bigint.Divide(a, b).Value)
	default:
		fmt.Println("Unknown operation:", op)
	}
}
