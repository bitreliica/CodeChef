package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Quote struct {
	Text   string   `json:"text"`
	Author string   `json:"author"`
	Tags   []string `json:"tags"`
}

var baseURL = "http://quotes.toscrape.com"

func main() {
	tagFilter := ""
	if len(os.Args) > 1 {
		tagFilter = os.Args[1]
	}

	if tagFilter == "" {
		fmt.Println("Starting full scrape of all quotes...")
	} else {
		fmt.Println("Starting scrape for tag: " + tagFilter)
	}

	startURL := buildStartingURL(tagFilter)

	allQuotes, err := scrapeAllPages(startURL)
	if err != nil {
		log.Fatalf("\nScraping failed: %v\n", err)
	}

	fmt.Println("\n\nScraping complete. Exporting to JSON...")
	err = exportToJSON(allQuotes, "quotes.json")
	if err != nil {
		log.Fatalf("Error saving file: %v\n", err)
	}

	fmt.Printf("Successfully saved %d quotes to quotes.json.\n", len(allQuotes))
}

func buildStartingURL(tag string) string {
	if tag == "" {
		return baseURL + "/page/1/"
	}
	return baseURL + "/tag/" + tag + "/page/1/"
}

func fetchAndParsePage(url string) (*goquery.Document, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("status code error: %d %s", res.StatusCode, res.Status)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, err
	}

	return doc, nil
}

func extractTags(s *goquery.Selection) []string {
	var tags []string

	s.Find(".tags .tag").Each(func(i int, sel *goquery.Selection) {
		tags = append(tags, strings.TrimSpace(sel.Text()))
	})

	return tags
}

func extractQuotesFromDoc(doc *goquery.Document) []Quote {
	var quotes []Quote

	doc.Find(".quote").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Find(".text").Text())
		author := strings.TrimSpace(s.Find(".author").Text())
		tags := extractTags(s)

		quotes = append(quotes, Quote{
			Text:   text,
			Author: author,
			Tags:   tags,
		})
	})

	return quotes
}

func getNextPageURL(doc *goquery.Document) string {
	href, exists := doc.Find(".next a").Attr("href")
	if !exists {
		return ""
	}
	return href
}

func scrapeAllPages(startURL string) ([]Quote, error) {
	var allQuotes []Quote
	currentURL := startURL
	pageCount := 0

	for {
		doc, err := fetchAndParsePage(currentURL)
		if err != nil {
			return nil, err
		}

		quotes := extractQuotesFromDoc(doc)
		allQuotes = append(allQuotes, quotes...)
		pageCount++

		fmt.Printf("\rScraped %d pages... (%d quotes collected)", pageCount, len(allQuotes))

		if pageCount > 50 {
			break
		}

		nextPath := getNextPageURL(doc)
		if nextPath == "" {
			break
		}

		currentURL = baseURL + nextPath
		time.Sleep(500 * time.Millisecond)
	}

	return allQuotes, nil
}

func exportToJSON(quotes []Quote, filename string) error {
	file, err := json.MarshalIndent(quotes, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, file, 0644)
}