package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithDebugf(log.Printf))
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var examples []string
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.bauhaus.hr/pretrazivanje/proizvodi?q=drveni+peleti%3AProductType%3ADrveni+peleti"),
		chromedp.WaitVisible(`.product-list-tiles`, chromedp.ByQuery),
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll(".price-tag__integer-digits")).map(q => q.textContent)
		`, &examples),
	)
	if err != nil {
		log.Fatal(err)
	}
	for i := range examples {
		fmt.Println(examples[i])
	}
}
