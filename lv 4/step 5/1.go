package main

import "errors"

type Account struct {
	balance float64
	owner   string
}

func NewAccount(owner string) *Account {
	return &Account{balance: 0, owner: owner}
}

func (a *Account) SetBalance(value float64) error {
	last := a.balance
	a.balance = value
	if a.balance < 0 {
		a.balance = last
		return errors.New("баланс мнеьше 0")
	}
	return nil
}

func (a *Account) GetBalance() float64 {
	return a.balance
}

func (a *Account) Deposit(value float64) error {
	last := a.balance
	a.balance += value
	if a.balance < 0 {
		a.balance = last
		return errors.New("баланс мнеьше 0")
	}
	return nil
}

func (a *Account) Withdraw(value float64) error {
	if value < 0 {
		return errors.New("Сумма снятия меньше 0")
	}
	last := a.balance
	a.balance -= value
	if a.balance < 0 {
		a.balance = last
		return errors.New("баланс мнеьше 0")
	}
	return nil
}
