package perplexity

import (
	"fmt"
	"net/http"
)

type PerplexityError struct {
	Message string
}

func (e *PerplexityError) Error() string {
	return e.Message
}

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

type APIResponseValidationError struct {
	*APIError
}

func NewAPIResponseValidationError(response *http.Response, body interface{}, message string) *APIResponseValidationError {
	if message == "" {
		message = "Data returned by API invalid for expected schema."
	}
	return &APIResponseValidationError{
		APIError: &APIError{
			Message:    message,
			StatusCode: response.StatusCode,
			Body:       body,
			Request:    response.Request,
			Response:   response,
		},
	}
}

type APIStatusError struct {
	*APIError
}

func NewAPIStatusError(message string, response *http.Response, body interface{}) *APIStatusError {
	return &APIStatusError{
		APIError: &APIError{
			Message:    message,
			StatusCode: response.StatusCode,
			Body:       body,
			Request:    response.Request,
			Response:   response,
		},
	}
}

type APIConnectionError struct {
	Message string
	Request *http.Request
}

func (e *APIConnectionError) Error() string {
	return e.Message
}

func NewAPIConnectionError(message string, request *http.Request) *APIConnectionError {
	if message == "" {
		message = "Connection error."
	}
	return &APIConnectionError{
		Message: message,
		Request: request,
	}
}

type APITimeoutError struct {
	*APIConnectionError
}

func NewAPITimeoutError(request *http.Request) *APITimeoutError {
	return &APITimeoutError{
		APIConnectionError: NewAPIConnectionError("Request timed out.", request),
	}
}

type BadRequestError struct {
	*APIStatusError
}

func NewBadRequestError(message string, response *http.Response, body interface{}) *BadRequestError {
	return &BadRequestError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}

type AuthenticationError struct {
	*APIStatusError
}

func NewAuthenticationError(message string, response *http.Response, body interface{}) *AuthenticationError {
	return &AuthenticationError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}

type PermissionDeniedError struct {
	*APIStatusError
}

func NewPermissionDeniedError(message string, response *http.Response, body interface{}) *PermissionDeniedError {
	return &PermissionDeniedError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}

type NotFoundError struct {
	*APIStatusError
}

func NewNotFoundError(message string, response *http.Response, body interface{}) *NotFoundError {
	return &NotFoundError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}

type ConflictError struct {
	*APIStatusError
}

func NewConflictError(message string, response *http.Response, body interface{}) *ConflictError {
	return &ConflictError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}

type UnprocessableEntityError struct {
	*APIStatusError
}

func NewUnprocessableEntityError(message string, response *http.Response, body interface{}) *UnprocessableEntityError {
	return &UnprocessableEntityError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}

type RateLimitError struct {
	*APIStatusError
}

func NewRateLimitError(message string, response *http.Response, body interface{}) *RateLimitError {
	return &RateLimitError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}

type InternalServerError struct {
	*APIStatusError
}

func NewInternalServerError(message string, response *http.Response, body interface{}) *InternalServerError {
	return &InternalServerError{
		APIStatusError: NewAPIStatusError(message, response, body),
	}
}
