package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/composed-ch/cloud-castle-backend/internal/config"
)

func main() {
	zone := flag.String("zone", "", "the zone for which the key is used")
	apiKey := flag.String("key", "", "API key")
	apiSecret := flag.String("secret", "", "API secret")
	tenant := flag.String("tenant", "", "Exoscale tenant (account name)")
	flag.Parse()

	if *tenant == "" {
		fmt.Fprintln(os.Stderr, "missing tenant")
		os.Exit(1)
	}

	ctx := context.Background()
	conn := config.MustGetConnection()
	defer conn.Close(ctx)

	_, err := conn.Exec(ctx,
		"insert into api_key (zone, api_key, api_secret, tenant) values ($1, $2, $3, $4)",
		zone, apiKey, apiSecret, tenant)
	if err != nil {
		fmt.Fprintf(os.Stderr, "inserting api key: %v\n", err)
		os.Exit(1)
	}
}
