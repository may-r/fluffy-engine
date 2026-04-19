package blocklist

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const maxBodySize = 10 * 1024 * 1024 // 10 MB guard

type FetchResult struct {
	Body        io.ReadCloser
	NotModified bool
	ETag        string
	LastModified string
}

type Fetcher struct {
	client  *http.Client
	etags   map[string]string
	lastMod map[string]string
	mu      sync.Mutex
}

func NewFetcher(timeout time.Duration) *Fetcher {
	return &Fetcher{
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: 10 * time.Second,
			},
		},
		etags:   make(map[string]string),
		lastMod: make(map[string]string),
	}
}

func (f *Fetcher) Fetch(ctx context.Context, url string) (*FetchResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	f.mu.Lock()
	if etag, ok := f.etags[url]; ok {
		req.Header.Set("If-None-Match", etag)
	}
	if lm, ok := f.lastMod[url]; ok {
		req.Header.Set("If-Modified-Since", lm)
	}
	f.mu.Unlock()

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", url, err)
	}

	if resp.StatusCode == http.StatusNotModified {
		resp.Body.Close()
		return &FetchResult{NotModified: true}, nil
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("unexpected status %d for %s", resp.StatusCode, url)
	}

	etag := resp.Header.Get("ETag")
	lm := resp.Header.Get("Last-Modified")

	f.mu.Lock()
	if etag != "" {
		f.etags[url] = etag
	}
	if lm != "" {
		f.lastMod[url] = lm
	}
	f.mu.Unlock()

	limited := io.NopCloser(io.LimitReader(resp.Body, maxBodySize))
	return &FetchResult{
		Body:         wrapBody(resp.Body, limited),
		ETag:         etag,
		LastModified: lm,
	}, nil
}

type wrappedBody struct {
	orig    io.Closer
	limited io.ReadCloser
}

func wrapBody(orig io.Closer, limited io.ReadCloser) io.ReadCloser {
	return &wrappedBody{orig: orig, limited: limited}
}

func (w *wrappedBody) Read(p []byte) (int, error) {
	return w.limited.Read(p)
}

func (w *wrappedBody) Close() error {
	w.limited.Close()
	return w.orig.Close()
}
