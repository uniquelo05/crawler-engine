package main

import (
    "fmt"
    "os"
)

func main() {
    if len(os.Args) > 1 && os.Args[1] == "--healthcheck" {
        fmt.Println("healthcheck: ok")
        os.Exit(0)
    }

    fmt.Println("Crawler Engine is running – version local")
    // TODO: implement real logic here
    select {}
}