package main

import (
	"errors"
	"fmt"
)

type ErrInvalidAmount struct {
	amount int64
}

var ErrBalanceInsufficient = errors.New("insufficient balance")

func (a ErrInvalidAmount) Error() string {
	return fmt.Sprintf("negative balance of %d", a.amount)
}

type Overdrawn interface {
	withdraw(amount int64) error
}

type Account struct {
	balance int64
}

func (a *Account) withdraw(amount int64) error {
	if a.balance < amount {
		return ErrBalanceInsufficient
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
		return fmt.Errorf("cannot pay : %w", err)
	}
	return err
}

func main() {
	// Valid
	account := Account{balance: 50}
	err := pay(&account, 10)
	fmt.Println("Balance is ", account.balance)

	// Negative amount
	err = pay(&account, -10)
	var e ErrInvalidAmount
	if errors.As(err, &e) {
		fmt.Println("Negative amount : ", e.amount)
	}

	// Withdraw too much
	err = pay(&account, 41)
	if errors.Is(err, ErrBalanceInsufficient) {
		fmt.Printf(err.Error())
		//fmt.Println("Insufficient balance : ", account.balance)
	}
}
