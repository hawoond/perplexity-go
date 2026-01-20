package resources

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/hawoond/perplexity-go/client"
	"github.com/hawoond/perplexity-go/types"
)

type SearchResource struct {
	client *client.Client
}

func NewSearchResource(c *client.Client) *SearchResource {
	return &SearchResource{client: c}
}

func (s *SearchResource) Create(ctx context.Context, params types.SearchCreateParams) (*types.SearchCreateResponse, error) {
	resp, err := s.client.DoRequest(ctx, http.MethodPost, "/search", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, s.client.HandleErrorResponse(resp)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result types.SearchCreateResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
