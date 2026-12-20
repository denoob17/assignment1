package bank

import "fmt"

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func (ba *BankAccount) addTransaction(kind string, amount float64) {
	ba.transactions = append(ba.transactions, Transaction{Type: kind, Amount: amount})
}

func (ba *BankAccount) GetTransactionHistory() []Transaction {
	return ba.transactions
}

func (ba *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	ba.Balance += amount
	ba.addTransaction("deposit", amount)
	return nil
}

func (ba *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > ba.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", ba.Balance)
	}
	ba.Balance -= amount
	ba.addTransaction("withdraw", amount)
	return nil
}

func (ba *BankAccount) GetBalance() float64 {
	return ba.Balance
}