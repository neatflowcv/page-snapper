package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

func waitForNetworkIdle(idleTime, maxWait time.Duration) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		if err := network.Enable().Do(ctx); err != nil {
			return err
		}

		listenCtx, cancelListen := context.WithCancel(ctx)
		defer cancelListen()

		var mu sync.Mutex
		inFlight := 0
		idleTimer := time.NewTimer(idleTime)
		maxTimer := time.NewTimer(maxWait)
		defer idleTimer.Stop()
		defer maxTimer.Stop()

		resetIdleLocked := func() {
			if !idleTimer.Stop() {
				select {
				case <-idleTimer.C:
				default:
				}
			}
			idleTimer.Reset(idleTime)
		}

		chromedp.ListenTarget(listenCtx, func(event interface{}) {
			mu.Lock()
			defer mu.Unlock()

			switch event.(type) {
			case *network.EventRequestWillBeSent:
				inFlight++
				resetIdleLocked()
			case *network.EventLoadingFinished, *network.EventLoadingFailed:
				if inFlight > 0 {
					inFlight--
				}
				if inFlight == 0 {
					resetIdleLocked()
				}
			}
		})

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-maxTimer.C:
				return nil
			case <-idleTimer.C:
				mu.Lock()
				idle := inFlight == 0
				mu.Unlock()
				if idle {
					return nil
				}
			}
		}
	})
}

func fetchRenderedHTML(url string, timeout time.Duration) (string, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()

	var html string
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Poll(`document.readyState`, nil,
			chromedp.WithPollingInterval(200*time.Millisecond),
		),
		waitForNetworkIdle(800*time.Millisecond, 10*time.Second),
		chromedp.OuterHTML("html", &html, chromedp.ByQuery),
	)
	if err != nil {
		return "", err
	}

	return html, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: %s <url> <output-file>\n", os.Args[0])
		os.Exit(1)
	}

	url := os.Args[1]
	outputPath := os.Args[2]

	html, err := fetchRenderedHTML(url, 30*time.Second)
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(outputPath, []byte(html), 0o644); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("saved rendered html to %s\n", outputPath)
}
