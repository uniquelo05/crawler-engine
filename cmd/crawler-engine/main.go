package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/uniquelo05/crawler-engine/internal/fetcher"
	"github.com/uniquelo05/crawler-engine/internal/parser"
	"github.com/uniquelo05/crawler-engine/internal/scheduler"
	"github.com/uniquelo05/crawler-engine/internal/storage"
)

const version = "local"

func main() {
	// Nếu không có argument nào → in help
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	switch os.Args[1] {

	case "crawl":
		crawl(os.Args[2:]) // truyền toàn bộ flag còn lại vào hàm crawl

	case "--help", "-h", "help":
		printUsage()

	case "--version", "-v":
		log.Printf("crawler-engine version %s", version)

	case "--healthcheck":
		log.Println("healthcheck: ok")

	default:
		log.Printf("Unknown command: %s", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

// Hàm crawl – giữ nguyên 99% code bạn đã viết
func crawl(args []string) {
	var startURL string
	fs := flag.NewFlagSet("crawl", flag.ExitOnError)
	fs.StringVar(&startURL, "url", "", "Starting URL to crawl (required)")
	fs.Parse(args)

	if startURL == "" {
		log.Fatal("Please provide --url")
	}

	log.Printf("Crawler Engine v%s started", version)
	log.Printf("Seed URL: %s", startURL)

	// Init modules (giữ nguyên code bạn đã viết)
	sched := scheduler.NewInMemoryScheduler()
	fetch := fetcher.NewHTTPFetcher()
	pars := parser.NewGoqueryParser()
	stor, err := storage.NewLocalStorage("./data") // trong container là /data
	if err != nil {
		log.Fatalf("Failed to init storage: %v", err)
	}

	// Enqueue seed
	sched.Enqueue(startURL)

	for sched.Length() > 0 {
		url, err := sched.Dequeue()
		if err != nil {
			break
		}

		log.Printf("Crawling: %s", url)

		result, err := fetch.Fetch(url)
		if err != nil {
			log.Printf("Fetch error %s: %v", url, err)
			continue
		}
		log.Printf("Fetched %s | %d | %s", url, result.StatusCode, result.Duration.Round(time.Millisecond))

		parsed, err := pars.Parse(result.Body, url)
		if err != nil {
			log.Printf("Parse error %s: %v", url, err)
		} else {
			log.Printf("Parsed %d links | title: %.50s...", len(parsed.Links), parsed.Title)
		}

		// Save
		if err := stor.SaveRaw(url, result.Body); err != nil {
			log.Printf("Save raw error: %v", err)
		}
		if parsed != nil {
			if err := stor.SaveParsed(url, parsed); err != nil {
				log.Printf("Save parsed error: %v", err)
			}
		}

		log.Printf("Saved to /data/raw & /data/parsed")
		time.Sleep(300 * time.Millisecond) // polite crawl
	}

	log.Println("DONE – All tasks completed")
}

func printUsage() {
	log.Printf(`Crawler Engine v%s

Usage:
  crawler-engine crawl --url=<url>
  crawler-engine --help
  crawler-engine --version
  crawler-engine --healthcheck

Example:
  docker run --rm -v "$(pwd)/data:/data" crawler-engine:local crawl --url=https://example.com
`, version)
}
