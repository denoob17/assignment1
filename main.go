package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/denoob17/assignment1/bank"
	"github.com/denoob17/assignment1/company"
	"github.com/denoob17/assignment1/library"
	"github.com/denoob17/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nMain Menu:")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		text, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(text)

		switch choice {
		case "1":
			library.RunLibraryMenu()
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunBankMenu()
		case "0":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}