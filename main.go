package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

func main() {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var productNames []string
	var integerDigits []string
	var decimalDigits []string
	var availiability []string
	err := chromedp.Run(ctx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			expr := cdp.TimeSinceEpoch(time.Now().Add(180 * 24 * time.Hour))
			err := network.
				SetCookie("favoriteFachcentrum", "955").
				WithExpires(&expr).
				WithDomain("www.bauhaus.hr").
				WithHTTPOnly(false).
				Do(ctx)
			if err != nil {
				return err
			}
			return nil
		}),
		chromedp.Navigate("https://www.bauhaus.hr/pretrazivanje/proizvodi?q=drveni+peleti%3AProductType%3ADrveni+peleti%3AvisiblePrice%3A2%3AvisiblePrice%3A10"),
		chromedp.WaitVisible(`.product-list-tiles`, chromedp.ByQuery),
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll(".product-list-tiles .product-list-tile__info__name div.product-list-tile__info__line")).map(q => q.textContent)
		`, &productNames),
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll(".product-list-tiles .price-tag__integer-digits")).map(q => q.textContent)
		`, &integerDigits),
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll(".product-list-tiles .price-tag__decimal-digits")).map(q => q.textContent)
		`, &decimalDigits),
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll(".product-list-tiles .product-list-tile__availability-store")).map(q => q.textContent.trim())
		`, &availiability),
	)
	if err != nil {
		log.Fatal(err)
	}
	for i := range productNames {
		fmt.Printf("%s: %s,%s\t%s\n", productNames[i], integerDigits[i], decimalDigits[i], availiability[i])
	}
}
