package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	Name      string `json:"name"`
	OK        bool   `json:"ok"`
	Status    int    `json:"status"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

type Poller struct {
	Client *http.Client
}

func NewPoller(timeout time.Duration) *Poller {
	return &Poller{Client: &http.Client{Timeout: timeout}}
}

func (p *Poller) Poll(ctx context.Context, ep Endpoint) Result {
	result := Result{Name: ep.Name}
	req, err := http.NewRequestWithContext(ctx, ep.Method, ep.URL, nil)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	req.Header.Set("User-Agent", "healthpoll/0.1")
	start := time.Now()
	resp, err := p.Client.Do(req)
	result.LatencyMS = time.Since(start).Milliseconds()
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	result.Status = resp.StatusCode
	result.OK = resp.StatusCode == ep.Expect
	if !result.OK {
		result.Error = fmt.Sprintf("got %d want %d", resp.StatusCode, ep.Expect)
	}
	return result
}

func (p *Poller) PollAll(ctx context.Context, endpoints []Endpoint) []Result {
	results := make([]Result, len(endpoints))
	var wg sync.WaitGroup
	for i, ep := range endpoints {
		wg.Add(1)
		go func(i int, ep Endpoint) {
			defer wg.Done()
			results[i] = p.Poll(ctx, ep)
		}(i, ep)
	}
	wg.Wait()
	return results
}
