package main

import (
	"fmt"
	"strings"

	"github.com/gocolly/colly/v2"
)

type Stock struct {
	company string
	price   string
	change  string
}

func main() {
	tickers := []string{"MSFT", "IBM", "GE"}
	stocks := []Stock{}

	c := colly.NewCollector(
		colly.AllowedDomains("finance.yahoo.com"),
	)

	c.OnHTML("section[data-testid='price-statistic']", func(e *colly.HTMLElement) {

		price := e.ChildText("span[data-testid='qsp-price']")
		change := e.ChildText("span[data-testid='qsp-price-change']")
		changePercent := e.ChildText("span[data-testid='qsp-price-change-percent']")

		ticker := strings.Split(e.Request.URL.Path, "/")[2]

		stocks = append(stocks, Stock{
			company: ticker,
			price:   price,
			change:  change + " " + changePercent,
		})
	})

	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting:", r.URL.String())
	})

	for _, t := range tickers {
		url := fmt.Sprintf("https://finance.yahoo.com/quote/%s", t)
		c.Visit(url)
	}

	for _, s := range stocks {
		fmt.Printf("%s | Price: %s | Change: %s\n", s.company, s.price, s.change)
	}
	fmt.Println(stocks)
}
