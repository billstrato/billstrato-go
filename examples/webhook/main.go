// A webhook receiver that keeps access in step with Billstrato.
//
//	BILLSTRATO_WEBHOOK_SECRET=whsec_… go run ./examples/webhook
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/billstrato/billstrato-go"
)

func main() {
	var mu sync.Mutex
	seen := map[string]bool{}       // event ids: deliveries may repeat
	access := map[string][]string{} // app user id -> entitlements

	h := billstrato.WebhookHandler(func(ctx context.Context, e *billstrato.Event) error {
		mu.Lock()
		defer mu.Unlock()
		if seen[e.ID] {
			return nil
		}
		seen[e.ID] = true
		switch e.Type {
		case billstrato.EventEntitlementsChanged:
			d, err := e.Decode()
			if err != nil {
				return err
			}
			access[d.Customer.AppUserID] = d.Active
			log.Printf("%s now owns %v", d.Customer.AppUserID, d.Active)
		case billstrato.EventSubscriptionDuplicate:
			d, _ := e.Decode()
			log.Printf("%s pays twice, refund one: %s", d.Customer.AppUserID, d.Hint)
		}
		return nil
	}, os.Getenv("BILLSTRATO_WEBHOOK_SECRET"))

	http.Handle("/billstrato/webhook", h)
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
