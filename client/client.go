package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/hawoond/perplexity-go/internal/retry"
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int
	timeout    time.Duration
}

type Option func(*Client)

func WithAPIKey(apiKey string) Option {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

func WithMaxRetries(maxRetries int) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.timeout = timeout
	}
}

func NewClient(opts ...Option) (*Client, error) {
	c := &Client{
		baseURL:    "https://api.perplexity.ai",
		maxRetries: 2,
		timeout:    900 * time.Second,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.apiKey == "" {
		c.apiKey = os.Getenv("PERPLEXITY_API_KEY")
	}

	if c.apiKey == "" {
		return nil, fmt.Errorf("the api_key client option must be set either by passing api_key to the client or by setting the PERPLEXITY_API_KEY environment variable")
	}

	if c.httpClient == nil {
		transport := &http.Transport{
			MaxIdleConns:        20,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
		}

		c.httpClient = &http.Client{
			Transport: transport,
			Timeout:   c.timeout,
		}
	}

	return c, nil
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, newAPIConnectionError(err.Error(), req)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "perplexity-go/0.1.0")

	retryConfig := retry.Config{
		MaxRetries:   c.maxRetries,
		InitialDelay: 500 * time.Millisecond,
		MaxDelay:     8 * time.Second,
	}

	return retry.Do(ctx, retryConfig, func() (*http.Response, error) {
		return c.httpClient.Do(req)
	})
}

func (c *Client) handleErrorResponse(resp *http.Response) error {
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return newAPIConnectionError("failed to read error response", resp.Request)
	}

	var body interface{}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		body = string(bodyBytes)
	}

	errMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))

	switch resp.StatusCode {
	case http.StatusBadRequest:
		return &BadRequestError{APIError: newAPIStatusError(errMsg, resp, body)}
	case http.StatusUnauthorized:
		return &AuthenticationError{APIError: newAPIStatusError(errMsg, resp, body)}
	case http.StatusForbidden:
		return &PermissionDeniedError{APIError: newAPIStatusError(errMsg, resp, body)}
	case http.StatusNotFound:
		return &NotFoundError{APIError: newAPIStatusError(errMsg, resp, body)}
	case http.StatusConflict:
		return &ConflictError{APIError: newAPIStatusError(errMsg, resp, body)}
	case http.StatusUnprocessableEntity:
		return &UnprocessableEntityError{APIError: newAPIStatusError(errMsg, resp, body)}
	case http.StatusTooManyRequests:
		return &RateLimitError{APIError: newAPIStatusError(errMsg, resp, body)}
	default:
		if resp.StatusCode >= 500 {
			return &InternalServerError{APIError: newAPIStatusError(errMsg, resp, body)}
		}
		return newAPIStatusError(errMsg, resp, body)
	}
}
