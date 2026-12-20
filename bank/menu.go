package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func RunBankMenu() {
	account := NewBankAccount("1", "Test User")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nBank Menu:")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Check Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")
		choice := readLine(reader)

		switch choice {
		case "1":
			fmt.Print("Enter deposit amount: ")
			amount, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid amount. Please enter a valid number.")
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Deposit failed:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			fmt.Print("Enter withdrawal amount: ")
			amount, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid amount. Please enter a valid number.")
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Withdrawal failed:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())
		case "4":
			transactions := account.GetTransactionHistory()
			if len(transactions) == 0 {
				fmt.Println("No transaction history available.")
			} else {
				fmt.Println("Transaction History:")
				for _, tx := range transactions {
					fmt.Printf("- %s: %.2f\n", tx.Type, tx.Amount)
				}
			}
		case "0":
			fmt.Println("Returning to main menu.")
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}