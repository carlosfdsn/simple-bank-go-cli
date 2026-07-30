package services

import (
	"bank/models"
	"fmt"
	"math/rand"
)

type AccountService struct{
	Accounts []*models.Account
}

func (s *AccountService) exists(number int) bool {
	for _, account := range s.Accounts {
		if account.Number == number {
			return true
		}
	}

	return false
}

func (s *AccountService) generateAccountNumber() int {
	for {
		number := rand.Intn(9000000) + 100000

		if !s.exists(number){
			return number
		}
	}
}

func (s *AccountService) CreateAccount(username string) *models.Account {
	account := &models.Account{
		Username: username,
		Number: s.generateAccountNumber(),
		Balance: 0,
	}

	s.Accounts = append(s.Accounts, account)

	return account

}

func (s *AccountService) Deposit(number int, value float64) error {
	for _, account := range s.Accounts {
		if account.Number == number {
			account.Balance += value
			return nil
		}
	}

	return fmt.Errorf("Account not found.")

}

func (s *AccountService) Withdraw(number int, value float64) error {
	for _, account := range s.Accounts {
		if account.Number == number {
			if account.Balance < value {
				return fmt.Errorf("Insufficient balance")
			}

			account.Balance -= value
			return nil
		}
	}

	return fmt.Errorf("Account not found")
}