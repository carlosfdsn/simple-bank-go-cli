package main

import (
	"bank/services"
	"fmt"
	"os"
	"os/exec"
	"runtime"
)	

func ClearScreen() {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	cmd.Run()

}

func main() {
	ClearScreen()
	
	accountService := services.AccountService{}

	// Create account
	account := accountService.CreateAccount("Carlos Fernando Dos Santos Neto")

	fmt.Println("Account created!")
	fmt.Println("Username:", account.Username)
	fmt.Println("Account number:", account.Number)
	fmt.Println("Balance:", account.Balance)

	// Deposit
	err := accountService.Deposit(account.Number, 500)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("\nDeposit completed!")
	fmt.Println("Balance:", account.Balance)

	// Withdraw
	err = accountService.Withdraw(account.Number, 200)

	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("\nWithdraw completed!")
	fmt.Println("Balance:", account.Balance)

}