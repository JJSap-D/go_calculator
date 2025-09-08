package main

import (
	"fmt"
)


func main(){
	var selection int;

	fmt.Printf("1. Addition\n2. Subtraction\n3. Multiplication\n4. Division\n")
	fmt.Scanf("%d", &selection)

	switch selection{
		case 1:
			num1, num2 := input_prompt()
			result := addition(num1, num2)
			fmt.Printf("The sum of %v plus %v is, %v", num1, num2, result)
		case 2:
			num1, num2 := input_prompt()
			result := subtraction(num1, num2)
			fmt.Printf("The difference of %v minus %v is, %v", num1, num2, result)
		case 3:
			num1, num2 := input_prompt()
			result := multiply(num1, num2)
			fmt.Printf("The product of %v multiplied by %v is, %v", num1, num2, result)
		case 4:
			division()
		default:
			fmt.Print("Hi")

	}
}

func input_prompt() (int, int){
	var num1, num2 int;
	fmt.Print("Enter first Number:")
	fmt.Scanf("%d", &num1)
	fmt.Print("Enter second Number:")
	fmt.Scanf("%d", &num2)
	return num1, num2
}


func multiply(num1 int, num2 int) int {
	var result int = num1*num2
	return result
}

func division() (float64, int) {
	var num1, num2 float64;
	fmt.Print("Enter first Number:")
	fmt.Scanf("%f", &num1)
	fmt.Print("Enter second Number:")
	fmt.Scanf("%f", &num2)
	var result float64 = num1/num2
	var remainder int = int(num1)%int(num2)
	fmt.Printf("%v divided by %v is %v.\nThe remainder is %v.", num1, num2, result, remainder)
	return result, remainder
}

func addition(num1 int, num2 int) int {
	var result int = num1+num2
	return result
}

func subtraction(num1 int, num2 int) int {
	var result int = num1-num2
	return result
}
