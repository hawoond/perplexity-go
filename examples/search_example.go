package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/hawoond/perplexity-go"
	"github.com/hawoond/perplexity-go/client"
	"github.com/hawoond/perplexity-go/types"
)

func main() {
	apiKey := os.Getenv("PERPLEXITY_API_KEY")
	if apiKey == "" {
		log.Fatal("PERPLEXITY_API_KEY environment variable is not set")
	}

	perplexityClient, err := perplexity.NewClient(
		client.WithAPIKey(apiKey),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	maxResults := 5
	params := types.SearchCreateParams{
		Query:      "latest AI developments 2024",
		MaxResults: &maxResults,
	}

	response, err := perplexityClient.Search.Create(ctx, params)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d results:\n\n", len(response.Results))
	for i, result := range response.Results {
		fmt.Printf("%d. %s\n", i+1, result.Title)
		fmt.Printf("   URL: %s\n", result.URL)
		if result.Snippet != nil {
			fmt.Printf("   Snippet: %s\n", *result.Snippet)
		}
		fmt.Println()
	}
}
