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

	params := types.CompletionCreateParams{
		Messages: []types.ChatMessageInput{
			{
				Role:    types.ChatRoleUser,
				Content: "Tell me about the latest developments in AI",
			},
		},
		Model: "sonar",
	}

	response, err := perplexityClient.Chat.Completions.Create(ctx, params)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Response ID: %s\n", response.ID)
	fmt.Printf("Model: %s\n", response.Model)
	
	if len(response.Choices) > 0 {
		choice := response.Choices[0]
		fmt.Printf("Message: %v\n", choice.Message.Content)
	}
}
