// Quickstart: is the customer allowed to use Pro, and book five credits.
//
//	BILLSTRATO_SECRET_KEY=sk_test_… go run ./examples/quickstart user_42
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/billstrato/billstrato-go"
)

func main() {
	client, err := billstrato.New(os.Getenv("BILLSTRATO_SECRET_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	user := "user_42"
	if len(os.Args) > 1 {
		user = os.Args[1]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	info, err := client.Customers.Info(ctx, user)
	if billstrato.IsCode(err, billstrato.CodeCustomerNotFound) {
		fmt.Println(user, "is not known yet")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pro:", info.HasEntitlement("pro"), "coins:", info.Balance("coins"))

	b, err := client.Credits.Consume(ctx, user, "coins", 5, fmt.Sprintf("example-%d", time.Now().UnixNano()), "example")
	switch {
	case errors.Is(err, billstrato.ErrInsufficientCredits):
		fmt.Println("not enough coins")
	case err != nil:
		log.Fatal(err)
	default:
		fmt.Println("coins left:", b.Balance)
	}
}
