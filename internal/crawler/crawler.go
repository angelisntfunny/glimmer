package crawler

import (
	"fmt"
	"strings"
	"time"

	"github.com/angelisntfunny/glimmer/internal/data"
	"github.com/gocolly/colly/v2"
)

type Crawler struct {
	collector *colly.Collector

	Identifier string
	UserAgent  string
	database   data.Database
}

// colly doesn't have something like this built in for some reason.
// this code respects the meta elements for blocking crawlers
// this is because i respect the site owners and i also don't want to be
// sued and/or killed by webmasters
//
// https://developers.google.com/search/docs/crawling-indexing/block-indexing
func onHeadElement(e *colly.HTMLElement, Identifier string) {
	e.ForEach("meta", func(_ int, el *colly.HTMLElement) {
		name := strings.ToLower(el.Attr("name"))
		content := strings.ToLower(el.Attr("content"))

		if name == "robots" || name == Identifier {
			if strings.Contains(content, "noindex") || strings.Contains(content, "none") {
				e.Request.Ctx.Put("noindex", "true")
			}
			if strings.Contains(content, "nofollow") || strings.Contains(content, "none") {
				e.Request.Ctx.Put("nofollow", "true")
			}
		}
	})
}

func onBodyElement(e *colly.HTMLElement) {
	selection := e.DOM.Clone()
	selection.Find("nav, header, footer, script, style, noscript, .nav .navbar .topbar .navigation #nav #navbar #topbar #navigation").Remove() // this is my attempt at cleaning up the text
	text := strings.Join(strings.Fields(selection.Text()), " ")

	e.Request.Ctx.Put("text", text)
}

func onLink(e *colly.HTMLElement) {
	xRobots := strings.ToLower(e.Response.Headers.Get("X-Robots-Tag"))
	if e.Request.Ctx.Get("nofollow") == "true" || strings.Contains(xRobots, "nofollow") || strings.Contains(xRobots, "none") {
		return
	}

	link := e.Request.AbsoluteURL(e.Attr("href"))
	if link != "" {
		e.Request.Visit(link)
	}
}

func onRequest(r *colly.Request) {
	fmt.Println("visiting:", r.URL)
}

func onScraped(r *colly.Response) {
	xRobots := strings.ToLower(r.Headers.Get("X-Robots-Tag"))
	if r.Ctx.Get("noindex") == "true" || strings.Contains(xRobots, "noindex") || strings.Contains(xRobots, "none") {
		fmt.Println("skipping index:", r.Request.URL)
		return
	}

	fmt.Println("page: " + r.Ctx.Get("text"))
}

func NewCrawler(Identifier string, UserAgent string) (*Crawler, error) {
	c := colly.NewCollector(
		colly.UserAgent(UserAgent),
		// colly.Async(true), // commented because i don't wanna accidentally dos google
	)
	err := c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 2,
		Delay:       2 * time.Second,
	})

	if err != nil {
		return nil, fmt.Errorf("error setting colly limit: %v", err)
	}

	c.IgnoreRobotsTxt = false

	c.OnHTML("head", func(e *colly.HTMLElement) { onHeadElement(e, Identifier) })
	c.OnHTML("a[href]", onLink)
	c.OnHTML("body", onBodyElement)
	c.OnRequest(onRequest)
	c.OnScraped(onScraped)

	return &Crawler{
		UserAgent:  UserAgent,
		Identifier: Identifier,
		collector:  c,
	}, nil
}

func (c *Crawler) ScrapeSite(url string) {
	fmt.Printf("starting scrape: %s\n", url)
	c.collector.Visit("https://crawler-test.com/")
}
