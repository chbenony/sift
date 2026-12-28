package graph

import (
	"os"
	"sift/internal/anthropic"
	"sift/internal/billing"
	"sift/internal/conversation"
	"sync"
	"time"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

// Stripe rejects start_time=0, so any minute-aligned time before the meters
// existed stands in for "all time"
var usageStart = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

const billingTimeout = 10 * time.Second

// adminSubject is the Auth0 sub claim authorized to call adminUsage.
var adminSubject = os.Getenv("ADMIN_SUBJECT")

// registeredApps is a small, deliberately hardcoded registry of apps whose
// usage adminUsage reports on. Add a line by hand if a new consumer shows up.
var registeredApps = []struct {
	Name             string
	StripeCustomerID string
}{
	{Name: "ecoute", StripeCustomerID: "cus_VWmF1aVWngVL3J"},
	{Name: "sift", StripeCustomerID: "cus_UxqbpxZxPhUhui"},
}

type Resolver struct {
	anthropicClient   *anthropic.Client
	reporter          billing.Reporter
	usageReader       billing.UsageReader
	conversationStore conversation.Store
	wg                *sync.WaitGroup
}

func NewResolver(client *anthropic.Client, reporter billing.Reporter, usageReader billing.UsageReader, conversationStore conversation.Store, wg *sync.WaitGroup) *Resolver {
	return &Resolver{
		anthropicClient:   client,
		reporter:          reporter,
		usageReader:       usageReader,
		conversationStore: conversationStore,
		wg:                wg,
	}
}
