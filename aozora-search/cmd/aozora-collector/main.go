package main

import (
	"fmt"
	"log"

	"github.com/hiroki-jandararin/aozora-search/scraper"
)

func main() {
	listURL := "https://www.aozora.gr.jp/index_pages/person879.html"

	entries, err := scraper.FindEntries(listURL)
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries {
		content, err := scraper.ExtractText(entry.ZipURL)
		if err != nil {
			log.Println("Error extracting text:", err)
			continue
		}
		fmt.Println(entry.Title, content)
	}
}