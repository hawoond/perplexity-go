package retry

import (
	"context"
	"math"
	"net/http"
	"time"
)

type Config struct {
	MaxRetries       int
	InitialDelay     time.Duration
	MaxDelay         time.Duration
	ShouldRetry      func(*http.Response, error) bool
}

func DefaultShouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	
	if resp == nil {
		return false
	}
	
	statusCode := resp.StatusCode
	return statusCode == http.StatusRequestTimeout ||
		statusCode == http.StatusConflict ||
		statusCode == http.StatusTooManyRequests ||
		statusCode >= 500
}

func Do(ctx context.Context, config Config, fn func() (*http.Response, error)) (*http.Response, error) {
	if config.ShouldRetry == nil {
		config.ShouldRetry = DefaultShouldRetry
	}
	
	var resp *http.Response
	var err error
	
	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		resp, err = fn()
		
		if !config.ShouldRetry(resp, err) {
			return resp, err
		}
		
		if attempt < config.MaxRetries {
			delay := calculateDelay(attempt, config.InitialDelay, config.MaxDelay)
			
			select {
			case <-ctx.Done():
				return resp, ctx.Err()
			case <-time.After(delay):
			}
		}
	}
	
	return resp, err
}

func calculateDelay(attempt int, initialDelay, maxDelay time.Duration) time.Duration {
	delay := float64(initialDelay) * math.Pow(2, float64(attempt))
	if delay > float64(maxDelay) {
		delay = float64(maxDelay)
	}
	return time.Duration(delay)
}
