package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	fs.SetOutput(stderr)
	interval := fs.Duration("interval", 5*time.Second, "delay between poll rounds")
	timeout := fs.Duration("timeout", 2*time.Second, "per-request timeout")
	once := fs.Bool("once", false, "poll once and exit")
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: healthpoll [flags] endpoints.ini")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if *interval <= 0 || *timeout <= 0 {
		fmt.Fprintln(stderr, "interval and timeout must be positive")
		return 2
	}

	cfg, err := LoadConfig(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	poller := NewPoller(*timeout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *once {
		results := poller.PollAll(ctx, cfg.Endpoints)
		printResults(stdout, results, *asJSON)
		return exitCode(results)
	}

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()
	for {
		results := poller.PollAll(ctx, cfg.Endpoints)
		printResults(stdout, results, *asJSON)
		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
		}
	}
}

func printResults(w io.Writer, results []Result, asJSON bool) {
	if asJSON {
		_ = RenderJSON(w, results)
		return
	}
	_ = RenderTable(w, results)
}

func exitCode(results []Result) int {
	for _, result := range results {
		if !result.OK {
			return 1
		}
	}
	return 0
}
