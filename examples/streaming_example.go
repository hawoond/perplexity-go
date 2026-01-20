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
				Content: "What is the capital of France?",
			},
		},
		Model: "sonar",
	}

	stream, err := perplexityClient.Chat.Completions.CreateStream(ctx, params)
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	fmt.Println("Streaming response:")
	for {
		chunk, ok := stream.Next()
		if !ok {
			break
		}
		
		if len(chunk.Choices) > 0 {
			delta := chunk.Choices[0].Delta
			if content, ok := delta.Content.(string); ok && content != "" {
				fmt.Print(content)
			}
		}
	}
	fmt.Println()

	if err := stream.Err(); err != nil {
		log.Fatal(err)
	}
}
