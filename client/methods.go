package client

import (
"context"
"net/http"
)

func (c *Client) DoRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
return c.doRequest(ctx, method, path, body)
}

func (c *Client) HandleErrorResponse(resp *http.Response) error {
return c.handleErrorResponse(resp)
}
