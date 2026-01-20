package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/hawoond/perplexity-go/client"
	"github.com/hawoond/perplexity-go/internal/sse"
	"github.com/hawoond/perplexity-go/types"
)

type ChatResource struct {
	client      *client.Client
	Completions *CompletionsResource
}

func NewChatResource(c *client.Client) *ChatResource {
	return &ChatResource{
		client:      c,
		Completions: NewCompletionsResource(c),
	}
}

type CompletionsResource struct {
	client *client.Client
}

func NewCompletionsResource(c *client.Client) *CompletionsResource {
	return &CompletionsResource{client: c}
}

func (c *CompletionsResource) Create(ctx context.Context, params types.CompletionCreateParams) (*types.StreamChunk, error) {
	if params.Stream != nil && *params.Stream {
		return nil, fmt.Errorf("use CreateStream for streaming responses")
	}

	resp, err := c.client.DoRequest(ctx, http.MethodPost, "/chat/completions", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.client.HandleErrorResponse(resp)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result types.StreamChunk
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

type StreamIterator struct {
	reader *sse.Reader
	resp   *http.Response
	err    error
}

func (s *StreamIterator) Next() (*types.StreamChunk, bool) {
	if s.err != nil {
		return nil, false
	}

	for {
		event, err := s.reader.Next()
		if err != nil {
			if err != io.EOF {
				s.err = err
			}
			return nil, false
		}

		if event.IsDone() {
			return nil, false
		}

		if !event.IsData() {
			continue
		}

		var chunk types.StreamChunk
		if err := json.Unmarshal([]byte(event.Data), &chunk); err != nil {
			s.err = err
			return nil, false
		}

		return &chunk, true
	}
}

func (s *StreamIterator) Err() error {
	return s.err
}

func (s *StreamIterator) Close() error {
	if s.resp != nil && s.resp.Body != nil {
		return s.resp.Body.Close()
	}
	return nil
}

func (c *CompletionsResource) CreateStream(ctx context.Context, params types.CompletionCreateParams) (*StreamIterator, error) {
	streamTrue := true
	params.Stream = &streamTrue

	resp, err := c.client.DoRequest(ctx, http.MethodPost, "/chat/completions", params)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.client.HandleErrorResponse(resp)
	}

	reader := sse.NewReader(resp.Body)
	return &StreamIterator{
		reader: reader,
		resp:   resp,
	}, nil
}
