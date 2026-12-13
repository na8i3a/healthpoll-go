package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
	"time"
)

// Result is the outcome of one health check.
type Result struct {
	Name       string
	URL        string
	StatusCode int
	Latency    time.Duration
	Err        error
}

// Poll performs one request against ep and records the latency.
func Poll(ctx context.Context, client *http.Client, ep Endpoint) Result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep.URL, nil)
	if err != nil {
		return Result{Name: ep.Name, URL: ep.URL, Latency: time.Since(start), Err: err}
	}
	pollCtx, cancel := context.WithTimeout(ctx, ep.Timeout)
	defer cancel()
	req = req.WithContext(pollCtx)
	resp, err := client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return Result{Name: ep.Name, URL: ep.URL, Latency: latency, Err: err}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return Result{Name: ep.Name, URL: ep.URL, StatusCode: resp.StatusCode, Latency: latency}
}

// PollAll checks all endpoints concurrently and preserves config order.
func PollAll(ctx context.Context, client *http.Client, endpoints []Endpoint) []Result {
	results := make([]Result, len(endpoints))
	var wg sync.WaitGroup
	for i := range endpoints {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = Poll(ctx, client, endpoints[i])
		}()
	}
	wg.Wait()
	return results
}

// RenderTable writes a compact aligned table of check results.
func RenderTable(w io.Writer, results []Result) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "NAME\tSTATUS\tCODE\tLATENCY\tDETAIL"); err != nil {
		return err
	}
	for _, result := range results {
		status := "UP"
		code := "-"
		detail := "-"
		if result.Err != nil {
			status = "DOWN"
			detail = cleanCell(result.Err.Error())
		} else {
			code = strconv.Itoa(result.StatusCode)
			if result.StatusCode < 200 || result.StatusCode >= 300 {
				status = "DOWN"
				detail = cleanCell(http.StatusText(result.StatusCode))
				if detail == "" {
					detail = "unexpected status"
				}
			}
		}
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", cleanCell(result.Name), status, code, result.Latency.Round(time.Millisecond), detail); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func cleanCell(value string) string {
	value = strings.ReplaceAll(value, "\t", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return strings.ReplaceAll(value, "\r", " ")
}
