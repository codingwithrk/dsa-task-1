package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)


var gobalReader = bufio.NewReader(os.Stdin)

func getInput(prompt string) (int, error) {
	fmt.Print(prompt)
	input, err := gobalReader.ReadString('\n')
	input = strings.TrimSpace(input)
	
	intReturn, err := strconv.Atoi(input)

	return intReturn, err
}

func isPrime(num int) bool {
	if num <= 1 {
		return false
	}
	for i := 2; i < num; i++ {
		if num%i == 0 {
			return false
		}
	}
	return true
}

func prompt()  {
	opt, _ := getInput("Choose option \n1 - Swaping Numbers \n2 - Check Even or Odd \n3 - Print 1 to 10 Prime Numbers \n0 - Exit \nPlease enter yoour option: ")

	switch opt {
		case 0:
			return
		case 1:
			swapingNumbers()
		case 2:
			checkEvenOdd()
		case 3:
			printPrimeNumbers()
		default:
			fmt.Println("Sorry, out of range.")
			prompt()
	}
}

// Step 1
func swapingNumbers()  {
	// Step 2
	a := 10
	b := 20

	// Step 3
	fmt.Println("Before swap:")
	fmt.Println("a =", a, "b =", b)

	// Step 4
	temp := a
	a = b
	b = temp

	// Step 5
	fmt.Println("After swap:")
	fmt.Println("a =", a, "b =", b)
}

// Step 1
func checkEvenOdd()  {
	// Step 2
	giveNumber, _ := getInput("Enter number to check Even or Odd: ")

	// Step 3
	if giveNumber%2 == 0 {
		// Step 4
		fmt.Printf("%d is a even", giveNumber)
	} else {
		// Step 4
		fmt.Printf("%d is a odd", giveNumber)
	}
}

// Step 1
func printPrimeNumbers() {
	// Step 2
	count := 0
	num := 2

	// Step 3
	for count < 10 {
		// Step 4
		if isPrime(num) {
			// Step 5
			fmt.Println(num)
			count++
		}
		num++
	}
}


func main()  {
	prompt()
}