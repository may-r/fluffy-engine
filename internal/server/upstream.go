package server

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

type Upstream struct {
	servers []string
	client  *dns.Client
	idx     atomic.Uint64
	timeout time.Duration
}

func NewUpstream(servers []string, timeout time.Duration) *Upstream {
	return &Upstream{
		servers: servers,
		client: &dns.Client{
			Net:     "udp",
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// Forward sends msg to upstreams in round-robin order, retrying on failure.
// Automatically upgrades to TCP if the UDP response is truncated.
func (u *Upstream) Forward(ctx context.Context, msg *dns.Msg) (*dns.Msg, time.Duration, error) {
	m := msg.Copy()
	m.RecursionDesired = true

	n := int(u.idx.Add(1)) % len(u.servers)
	for i := 0; i < len(u.servers); i++ {
		server := u.servers[(n+i)%len(u.servers)]

		resp, rtt, err := u.client.ExchangeContext(ctx, m, server)
		if err != nil {
			continue
		}

		if resp.Truncated {
			tcpClient := &dns.Client{Net: "tcp", Timeout: u.timeout}
			resp, rtt, err = tcpClient.ExchangeContext(ctx, m, server)
			if err != nil {
				continue
			}
		}

		return resp, rtt, nil
	}

	return nil, 0, fmt.Errorf("all upstreams failed for %s", msg.Question[0].Name)
}
