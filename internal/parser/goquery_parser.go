package parser

import (
    "net/url"
    "strings"
    "fmt"

    "github.com/PuerkitoBio/goquery"
)

type GoqueryParser struct{}

func NewGoqueryParser() *GoqueryParser {
    return &GoqueryParser{}
}

func (p *GoqueryParser) Parse(html []byte, baseURL string) (*ParseResult, error) {
    doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(html)))
    if err != nil {
        return nil, err
    }

    result := &ParseResult{
        Headers: make(map[string][]string),
    }

    // Title
    result.Title = strings.TrimSpace(doc.Find("title").First().Text())

    // Meta description
    doc.Find("meta[name=description]").Each(func(i int, s *goquery.Selection) {
        if desc, exists := s.Attr("content"); exists {
            result.MetaDesc = desc
        }
    })

    // Headers H1-H6
    for i := 1; i <= 6; i++ {
        tag := fmt.Sprintf("h%d", i)
        doc.Find(tag).Each(func(_ int, s *goquery.Selection) {
            text := strings.TrimSpace(s.Text())
            if text != "" {
                result.Headers[tag] = append(result.Headers[tag], text)
            }
        })
    }

    // Links
    base, _ := url.Parse(baseURL)
    doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
        if href, exists := s.Attr("href"); exists {
            abs := resolveURL(href, base)
            if abs != "" {
                result.Links = append(result.Links, abs)
            }
        }
    })

    return result, nil
}

// Helper resolve relative URL
func resolveURL(href string, base *url.URL) string {
    u, err := url.Parse(href)
    if err != nil {
        return ""
    }
    return base.ResolveReference(u).String()
}