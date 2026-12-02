package gateway

// W2 Studio-side delivery transport: sends bundle_deliver commands to
// generator sprites. The envelope BuildID carries the manifest ID
// (correlation for a session-less command). Single attempt; the
// delivery worker owns retry policy via the outbox.

import (
	"context"
)

type DeliverClient struct {
	Client *Client
	Key    []byte
}

func NewDeliverClient(key []byte) *DeliverClient {
	return &DeliverClient{Client: &Client{Retries: 0}, Key: key}
}

func (d *DeliverClient) Deliver(ctx context.Context, target, manifestID, digest, ref string) error {
	_, err := d.Client.Send(ctx, target, d.Key, manifestID, CmdBundleDeliver, map[string]any{
		"manifest_id": manifestID, "digest": digest, "ref": ref,
	})
	return err
}
