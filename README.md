# Assignment 1 – Go Basics

A console program in Go made of four small packages. Each package models a
simple domain and shows one set of Go features: structs, methods, maps,
slices, interfaces and error handling.

## How to run

You need Go installed. From the `assignment1` folder:

    go run .

Check the code with:

    gofmt -l .
    go vet ./...

Both commands print nothing if everything is fine.

## How it works

`main.go` shows a main menu. Type a number and press Enter:

    1. Library
    2. Shapes
    3. Company
    4. Bank
    0. Exit

Each exercise lives in its own package:

- **library** – a book collection. Books are stored in a `map[string]Book`
  keyed by ID. You can add a book, borrow it, return it and list available
  books. Errors (duplicate ID, book not found, already borrowed, not
  borrowed) are returned by the methods and printed by the menu.
- **shapes** – an interface `Shape` with `Area()` and `Perimeter()`.
  `Rectangle`, `Circle`, `Square` and `Triangle` (Heron's formula)
  implement it. They are stored in a `[]Shape` and printed in a loop.
- **company** – an interface `Employee` with `GetDetails()`.
  `FullTimeEmployee` and `PartTimeEmployee` implement it. `Company` keeps
  them in a `map[uint64]Employee`. Adding an existing ID returns an error.
- **bank** – a `BankAccount` with `Deposit`, `Withdraw` and `GetBalance`.
  Every successful operation is appended to a slice of transactions.
  Invalid amounts and withdrawals above the balance are refused and not
  recorded. The bank has its own menu with transaction history.

## Project structure

    assignment1/
    ├── main.go        main menu
    ├── library/       package library
    ├── shapes/        package shapes
    ├── company/       package company
    ├── bank/          package bank
    ├── README.md
    ├── DECISIONS.md
    └── AI_USAGE.md

## Sample sessions

(Replace each block with real output from your terminal.)

### Library

    > 1
    ID: B1
    Title: The Go Programming Language
    Author: Donovan
    Book added.
    > 1
    ID: B1
    Error: book with this ID already exists: B1
    > 2
    Enter Book ID to borrow: B7
    Error: book not found: B7

### Shapes

    (paste the output of menu option 2)

### Company

    (paste the output of menu option 3)

### Bank

    (paste a session: deposit 0 refused, deposit 100, withdraw 500 refused,
    withdraw 30, balance 70.00, history with two entries)