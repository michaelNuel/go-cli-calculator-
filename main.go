package main

import (
	"fmt"
)

func main() {
	fmt.Println("Welcome to a simple CLI Calculator")

	var option int
	result := 0.0
	var number1, number2 float64

	for true {
		fmt.Println("\n1. Addition, \n2. Subtraction, \n3. Multiplication, \n4. Division, \n5. Exit")
		fmt.Print("Select an Option: ")

		//user input

		if _, err := fmt.Scanln(&option); err != nil {
			fmt.Println("Invalid Option. Please enter a valid option")
			continue
		}

		if option <= 0 || option > 5 {
			fmt.Println("Invalid Option. Please enter a valid option")
			continue
		}

		if option == 5 {
			fmt.Println("Exiting the calculator. Goodbye!")
			break
		}
		fmt.Print("Enter first number: ")
		if _, err := fmt.Scanln(&number1); err != nil {
			fmt.Println("Invalid input. Please enter a valid number.")
			continue
		}

		fmt.Print("Enter second number: ")
		if _, err := fmt.Scanln(&number2); err != nil {
			fmt.Println("Invalid input. Please enter a valid number.")
			continue
		}

		if option == 4 && number2 == 0 {
			fmt.Println("Error: Division by zero is not allowed.")
			continue
		}

		switch option {
		case 1:
			result = number1 + number2
			fmt.Printf("%g + %g = %g\n", number1, number2, result)
		case 2:
			result = number1 - number2
			fmt.Printf("%g - %g = %g\n", number1, number2, result)
		case 3:
			result = number1 * number2
			fmt.Printf("%g * %g = %g\n", number1, number2, result)
		case 4:
			result = number1 / number2
			fmt.Printf("%g / %g = %g\n", number1, number2, result)
		}
	}

	fmt.Println("Thank you for using the calculator!")
}
