package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptrace"
	"time"
)

func main() {
	ctx := context.Background()

	trace := &httptrace.ClientTrace{
		GotConn: func(gci httptrace.GotConnInfo) {
			log.Printf("reused=%v idle=%v", gci.Reused, gci.WasIdle)
		},
	}

	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 30,
		IdleConnTimeout:     90 * time.Second,
		MaxConnsPerHost:     30,
	}

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
	}

	ctx = httptrace.WithClientTrace(ctx, trace)
	for _ = range 10 {
		reqCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "https://github.com/kokoichi206", nil)
		if err != nil {
			cancel()
			panic(err)
		}
		res, err := client.Do(req)
		if err != nil {
			cancel()
			panic(err)
		}
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
		cancel()
	}
}
