package perplexity

import (
	"github.com/hawoond/perplexity-go/client"
	"github.com/hawoond/perplexity-go/resources"
)

type Perplexity struct {
	client *client.Client
	Chat   *resources.ChatResource
	Search *resources.SearchResource
}

func NewClient(opts ...client.Option) (*Perplexity, error) {
	c, err := client.NewClient(opts...)
	if err != nil {
		return nil, err
	}

	return &Perplexity{
		client: c,
		Chat:   resources.NewChatResource(c),
		Search: resources.NewSearchResource(c),
	}, nil
}
