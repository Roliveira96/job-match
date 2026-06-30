package messaging

import (
	"fmt"

	"github.com/job-match/backend/internal/config"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type Client struct {
	Conn      *nats.Conn
	JetStream jetstream.JetStream
}

func NewNATS(cfg config.NATSConfig) (*Client, error) {
	nc, err := nats.Connect(cfg.URL,
		nats.Name("job-match-api"),
		nats.MaxReconnects(-1),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	js, err := jetstream.New(nc)
	if err != nil {
		return nil, fmt.Errorf("jetstream init: %w", err)
	}

	return &Client{Conn: nc, JetStream: js}, nil
}

func (c *Client) Close() {
	c.Conn.Drain()
}
