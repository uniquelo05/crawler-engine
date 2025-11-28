package storage

import "github.com/uniquelo05/crawler-engine/internal/parser"

type Storage interface {
    SaveRaw(url string, data []byte) error
    SaveParsed(url string, parsed *parser.ParseResult) error
}