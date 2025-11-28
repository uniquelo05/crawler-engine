package parser

type ParseResult struct {
    Title       string
    MetaDesc    string
    Headers     map[string][]string // key: "h1", "h2"...
    Links       []string
}

type Parser interface {
    Parse(html []byte, baseURL string) (*ParseResult, error)
}