package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunLibraryMenu() {
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nLibrary Menu:")
		fmt.Println("1. Add Book")
		fmt.Println("2. Borrow Book")
		fmt.Println("3. Return Book")
		fmt.Println("4. List Available Books")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")
		choice := readLine(reader)

		switch choice {
		case "1":
			fmt.Print("ID: ")
			id := readLine(reader)
			fmt.Print("Title: ")
			title := readLine(reader)
			fmt.Print("Author: ")
			author := readLine(reader)
			if err := lib.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			fmt.Print("Enter Book ID to borrow: ")
			id := readLine(reader)
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully.")
			}

		case "3":
			fmt.Print("Enter Book ID to return: ")
			id := readLine(reader)
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully.")
			}
		case "4":
			availableBooks := lib.ListAvailableBooks()
			if len(availableBooks) == 0 {
				fmt.Println("No available books.")
			} else {
				fmt.Println("Available books:")
				for _, book := range availableBooks {
					fmt.Printf("- %s by %s (ID: %s)\n", book.Title, book.Author, book.ID)
				}
			}

		case "0":
			fmt.Println("Exiting the library menu.")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
