package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/miekg/dns"
	"github.com/user/fluffy-engine/internal/blocklist"
	"github.com/user/fluffy-engine/internal/metrics"
)

const blockSOATTL = 900

type Handler struct {
	manager   *blocklist.Manager
	upstream  *Upstream
	cache     *Cache
	stats     *metrics.Metrics
	blockMode string
	logger    *slog.Logger
}

func NewHandler(
	manager *blocklist.Manager,
	upstream *Upstream,
	cache *Cache,
	stats *metrics.Metrics,
	blockMode string,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		manager:   manager,
		upstream:  upstream,
		cache:     cache,
		stats:     stats,
		blockMode: blockMode,
		logger:    logger,
	}
}

func (h *Handler) ServeDNS(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		dns.HandleFailed(w, r)
		return
	}

	q := r.Question[0]
	h.stats.IncrTotal()

	// cache lookup
	if cached := h.cache.Get(q.Name, q.Qtype); cached != nil {
		cached.Id = r.Id
		h.stats.IncrCacheHit()
		w.WriteMsg(cached)
		return
	}

	if h.manager.IsBlocked(q.Name) {
		h.stats.IncrBlocked()
		h.logger.Debug("blocked", "domain", q.Name, "client", w.RemoteAddr())
		resp := h.buildBlockResponse(r, q)
		h.cache.Set(q.Name, q.Qtype, resp)
		w.WriteMsg(resp)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	upstream, rtt, err := h.upstream.Forward(ctx, r)
	if err != nil {
		h.stats.IncrUpstreamError()
		h.logger.Warn("upstream error", "domain", q.Name, "err", err)
		dns.HandleFailed(w, r)
		return
	}

	h.stats.ObserveUpstreamRTT(rtt)
	h.cache.Set(q.Name, q.Qtype, upstream)
	w.WriteMsg(upstream)
}

func (h *Handler) buildBlockResponse(r *dns.Msg, q dns.Question) *dns.Msg {
	m := new(dns.Msg)
	m.SetReply(r)
	m.Authoritative = true
	m.RecursionAvailable = false

	if h.blockMode == "null" {
		if q.Qtype == dns.TypeA || q.Qtype == dns.TypeANY {
			m.Answer = append(m.Answer, &dns.A{
				Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
				A:   zeroIP4,
			})
		}
		if q.Qtype == dns.TypeAAAA || q.Qtype == dns.TypeANY {
			m.Answer = append(m.Answer, &dns.AAAA{
				Hdr:  dns.RR_Header{Name: q.Name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
				AAAA: zeroIP6,
			})
		}
	} else {
		m.Rcode = dns.RcodeNameError
		m.Ns = []dns.RR{blockSOA(q.Name)}
	}

	return m
}

func blockSOA(qname string) *dns.SOA {
	return &dns.SOA{
		Hdr:     dns.RR_Header{Name: ".", Rrtype: dns.TypeSOA, Class: dns.ClassINET, Ttl: blockSOATTL},
		Ns:      "ns.fluffy-engine.",
		Mbox:    "hostmaster.fluffy-engine.",
		Serial:  1,
		Refresh: 900,
		Retry:   900,
		Expire:  900,
		Minttl:  blockSOATTL,
	}
}

var (
	zeroIP4 = []byte{0, 0, 0, 0}
	zeroIP6 = []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
)
