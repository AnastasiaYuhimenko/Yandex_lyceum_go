package main

import (
	"errors"
)

var Balance = 0.0
var balanceIsIncorrect = errors.New("balance is incorrect")
var ammountIsIncorrect = errors.New("amount is incorrect")

func topUpBalance(amount float64) error {
	if amount <= 0 {
		return ammountIsIncorrect
	}
	Balance += amount
	return nil
}

func chargeFromBalance(amount float64) error {
	if amount <= 0 {
		return ammountIsIncorrect
	}
	if amount > Balance {
		return ammountIsIncorrect
	}
	Balance -= amount

	return nil
}

func TopUpAndGetBalance(amount float64) (float64, error) {
	err := topUpBalance(amount)
	if err != nil {
		return 0, err
	}
	if Balance < 0 {
		return 0, balanceIsIncorrect
	}
	return Balance, nil
}

func ChargeFromAndGetBalance(amount float64) (float64, error) {
	err := chargeFromBalance(amount)
	if err != nil {
		return 0, err
	}
	if Balance < 0 {
		return 0, balanceIsIncorrect
	}
	return Balance, nil
}
