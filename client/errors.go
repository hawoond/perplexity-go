package client

import (
	"fmt"
	"net/http"
)

type APIError struct {
	Message    string
	StatusCode int
	Body       interface{}
	Request    *http.Request
	Response   *http.Response
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (status %d): %s", e.StatusCode, e.Message)
}

type APIConnectionError struct {
	Message string
	Request *http.Request
}

func (e *APIConnectionError) Error() string {
	return e.Message
}

func newAPIConnectionError(message string, request *http.Request) *APIConnectionError {
	if message == "" {
		message = "Connection error."
	}
	return &APIConnectionError{
		Message: message,
		Request: request,
	}
}

type BadRequestError struct {
	*APIError
}

type AuthenticationError struct {
	*APIError
}

type PermissionDeniedError struct {
	*APIError
}

type NotFoundError struct {
	*APIError
}

type ConflictError struct {
	*APIError
}

type UnprocessableEntityError struct {
	*APIError
}

type RateLimitError struct {
	*APIError
}

type InternalServerError struct {
	*APIError
}

func newAPIStatusError(message string, response *http.Response, body interface{}) *APIError {
	return &APIError{
		Message:    message,
		StatusCode: response.StatusCode,
		Body:       body,
		Request:    response.Request,
		Response:   response,
	}
}
