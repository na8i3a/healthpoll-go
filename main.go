package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	fs.SetOutput(stderr)
	interval := fs.Duration("interval", 5*time.Second, "delay between poll cycles")
	once := fs.Bool("once", false, "run one poll cycle and exit")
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
	if *interval <= 0 {
		fmt.Fprintln(stderr, "healthpoll: interval must be positive")
		return 2
	}
	file, err := os.Open(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "healthpoll: %v\n", err)
		return 2
	}
	defer file.Close()
	endpoints, err := ParseEndpoints(file)
	if err != nil {
		fmt.Fprintf(stderr, "healthpoll: %v\n", err)
		return 2
	}
	client := &http.Client{}
	for {
		results := PollAll(context.Background(), client, endpoints)
		if err := RenderTable(stdout, results); err != nil {
			fmt.Fprintf(stderr, "healthpoll: render: %v\n", err)
			return 2
		}
		if *once {
			return 0
		}
		fmt.Fprintf(stdout, "\nNext poll in %s\n", *interval)
		time.Sleep(*interval)
	}
}
