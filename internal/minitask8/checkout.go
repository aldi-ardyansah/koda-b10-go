package minitask8

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type IPay interface {
	Pay()
}

func Pay(p IPay) {
	p.Pay()
}

type Bank struct {
	Amount int
}

func (b *Bank) Pay() {
	fmt.Printf("Bank payment successful with amount %d\n\n", b.Amount)
}

type Online struct {
	Amount int
}

func (o *Online) Pay() {
	fmt.Printf("Online payment successful with amount %d\n\n", o.Amount)
}

type Fictive struct {
	Amount int
}

func HandleCheckout() {
	reader := bufio.NewReader(os.Stdin)

	// Bank Payment
	fmt.Print("Enter bank payment amount: ")
	bankInput, _ := reader.ReadString('\n')
	bankAmount, err := strconv.Atoi(strings.TrimSpace(bankInput))
	if err != nil || bankAmount <= 0 {
		fmt.Println("Amount must be greater than 0!")
		return
	}

	bank := Bank{Amount: bankAmount}
	Pay(&bank)

	// Online Payment
	fmt.Print("Enter online payment amount: ")
	onlineInput, _ := reader.ReadString('\n')
	onlineAmount, err := strconv.Atoi(strings.TrimSpace(onlineInput))
	if err != nil || onlineAmount <= 0 {
		fmt.Println("Amount must be greater than 0!")
		return
	}

	online := Online{Amount: onlineAmount}
	Pay(&online)

	// Fictive Payment
	fmt.Print("Enter fictive payment amount: ")
	fictiveInput, _ := reader.ReadString('\n')
	fictiveAmount, err := strconv.Atoi(strings.TrimSpace(fictiveInput))
	fictive := []int{fictiveAmount}
	if fictive[0] <= 0 {
		fmt.Println("Fictive payment amounts must be greater than zero")
	}
}
