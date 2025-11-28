package main

import (
    "flag"
    "log"
    "time"

    "github.com/uniquelo05/crawler-engine/internal/fetcher"
    "github.com/uniquelo05/crawler-engine/internal/parser"
    "github.com/uniquelo05/crawler-engine/internal/scheduler"
    "github.com/uniquelo05/crawler-engine/internal/storage"
)

func main() {
    var startURL string
    flag.StringVar(&startURL, "url", "", "Starting URL to crawl")
    flag.Parse()

    if startURL == "" {
        log.Fatal("Please provide --url")
    }

    // Init modules
    sched := scheduler.NewInMemoryScheduler()
    fetch := fetcher.NewHTTPFetcher()
    pars := parser.NewGoqueryParser()
    stor, _ := storage.NewLocalStorage("./data")

    // Enqueue seed
    sched.Enqueue(startURL)

    for sched.Length() > 0 {
        url, err := sched.Dequeue()
        if err != nil {
            break
        }

        log.Printf("Crawling: %s", url)

        // fetchStart := time.Now()
        result, err := fetch.Fetch(url)
        if err != nil {
            log.Printf("Fetch error %s: %v", url, err)
            continue
        }
        log.Printf("Fetched %s | %d | %s", url, result.StatusCode, result.Duration)

        parseStart := time.Now()
        parsed, err := pars.Parse(result.Body, url)
        if err != nil {
            log.Printf("Parse error %s: %v", url, err)
        } else {
            log.Printf("Parsed | %s", time.Since(parseStart))
        }

        // Save
        stor.SaveRaw(url, result.Body)
        if parsed != nil {
            stor.SaveParsed(url, parsed)
        }

        log.Printf("Saved to ./data/raw & ./data/parsed")
        
    }

    log.Println("DONE")
    
}