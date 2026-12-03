// Package stubsdk is the curation fixture-shape stand-in: a default
// constructor (banned in handlers) plus an injected-transport form.
package stubsdk

type Client struct{}

func NewClient() *Client { return &Client{} }

func NewClientWithTransport(any) *Client { return &Client{} }
