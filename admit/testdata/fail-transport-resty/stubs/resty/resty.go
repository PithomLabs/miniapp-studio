// Package resty is a local stub standing in for the HTTP client:
// admission is textual, so only the import path matters.
package resty

type Client struct{}

func New() *Client { return &Client{} }
