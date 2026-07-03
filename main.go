package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "healthpoll:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	interval := fs.Duration("interval", 5*time.Second, "pause between polling rounds")
	timeout := fs.Duration("timeout", 3*time.Second, "per-request deadline")
	once := fs.Bool("once", false, "run one round and exit")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: healthpoll <endpoints.ini> [flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one config file")
	}
	if *interval <= 0 || *timeout <= 0 {
		return fmt.Errorf("interval and timeout must be positive")
	}

	endpoints, err := ParseConfig(fs.Arg(0))
	if err != nil {
		return err
	}

	poller := NewPoller(*timeout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	for {
		results := poller.Poll(ctx, endpoints)
		fmt.Print(FormatTable(results))
		ok, bad := Summary(results)
		fmt.Printf("%d ok, %d failing\n", ok, bad)
		if *once {
			if bad > 0 {
				return fmt.Errorf("%d endpoint(s) failing", bad)
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(*interval):
		}
	}
}
