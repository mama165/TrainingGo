package main

import (
	"errors"
	"fmt"
)

type ErrInvalidAmount struct {
	amount int64
}

type ErrBalanceInsufficient struct {
	balance int64
}

func (e ErrInvalidAmount) Error() string {
	return fmt.Sprintf("amount is negative of %d", e.amount)
}

func (e ErrBalanceInsufficient) Error() string {
	return fmt.Sprintf("insufficient balance %d", e.balance)
}

type Overdrawn interface {
	withdraw(amount int64) error
}

type Account struct {
	balance int64
}

func (a *Account) withdraw(amount int64) error {
	if a.balance < amount {
		return ErrBalanceInsufficient{a.balance}
	}
	a.balance -= amount
	return nil
}

func pay(o Overdrawn, amount int64) error {
	if o == nil {
		return errors.New("undefined Interface Overdrawn")
	}
	if amount <= 0 {
		return ErrInvalidAmount{amount}
	}
	err := o.withdraw(amount)
	if err != nil {
		return fmt.Errorf("cannot pay with amount %d : %w", amount, err)
	}
	return nil
}

func main() {
	// Valid
	account := Account{balance: 50}
	err := pay(&account, 10)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Balance is ", account.balance)

	// Negative amount
	err = pay(&account, -10)
	var e ErrInvalidAmount
	if errors.As(err, &e) {
		fmt.Println("Negative amount : ", e.amount)
	}

	// Withdraw too much
	err = pay(&account, 41)
	var b ErrBalanceInsufficient
	if errors.As(err, &b) {
		fmt.Println(err)
	}
}
