package main

import (
	"fmt"

	"github.com/gocolly/colly"
)

const (
	smtu = "https://abit.smtu.ru/listrait/"
	// and other sites...
)

func main() {
	c := colly.NewCollector()

	c.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/111.0.0.0 Safari/537.36"

	c.OnResponse(func(e *colly.Response) {
		fmt.Println("Response")
	})

	c.OnHTML("#basic-datatable_3_1", func(e *colly.HTMLElement) {
		e.ForEach("tr", func(_ int, child *colly.HTMLElement) {
			child.ForEach("a[href]", func(_ int, link *colly.HTMLElement) {
				href := link.Attr("href")
				fmt.Println(href)
			})
		})
	})

	c.Visit(smtu)

	fmt.Println("Hi")
}
