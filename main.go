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

	// Criar primeira conta
	account1 := accountService.CreateAccount("Carlos Fernando Dos Santos Neto")

	fmt.Println("Account created!")
	fmt.Println("Username:", account1.Username)
	fmt.Println("Account number:", account1.Number)
	fmt.Println("Balance:", account1.Balance)

	// Deposit Account 1
	err := accountService.Deposit(account1.Number, 500)
	if err != nil {
		fmt.Println("Deposit failed:", err)
		return
	}
	fmt.Println("\nDeposit completed!")
	fmt.Println("Balance Account 1:", account1.Balance)

	// Criar segunda conta
	account2 := accountService.CreateAccount("Maria Vanessa Ivony da Silva")

	fmt.Println("\nAccount created!")
	fmt.Println("Username:", account2.Username)
	fmt.Println("Account number:", account2.Number)
	fmt.Println("Balance:", account2.Balance)

	// Deposit Account 2
	err = accountService.Deposit(account2.Number, 500)
	if err != nil {
		fmt.Println("Deposit failed:", err)
		return
	}
	fmt.Println("\nDeposit completed!")
	fmt.Println("Balance Account 2:", account2.Balance)

	// Executar Transferência
	fmt.Println("\n--- Realizando Transferência ---")
	err = accountService.Transfer(account1, account2.Number, 150)
	if err != nil {
		fmt.Println("Transfer failed:", err)
		return
	}

	fmt.Println("Transferência concluída com sucesso!")
	fmt.Println("Saldo final Account 1:", account1.Balance) // 350
	fmt.Println("Saldo final Account 2:", account2.Balance) // 650
}