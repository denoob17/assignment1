package library

import (
	"fmt"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(book Book) error {
	if _, exists := l.books[book.ID]; exists {
		return fmt.Errorf("book with this ID already exists: %s", book.ID)
	}
	l.books[book.ID] = book
	return nil
}

func (l *Library) BorrowBook(bookID string) error {
	book, exists := l.books[bookID]
	if !exists {
		return fmt.Errorf("book not found: %s", bookID)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book is already borrowed: %s", bookID)
	}
	book.IsBorrowed = true
	l.books[bookID] = book
	return nil
}

func (l *Library) ReturnBook(bookID string) error {
	book, exists := l.books[bookID]
	if !exists {
		return fmt.Errorf("book not found: %s", bookID)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book is not borrowed: %s", bookID)
	}
	book.IsBorrowed = false
	l.books[bookID] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var availableBooks []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}
