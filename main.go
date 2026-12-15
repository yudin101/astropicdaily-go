package main

import (
	"fmt"
	"os"
)

const (
	bold   = "\u001b[1m"
	yellow = "\u001b[33m"
	red    = "\u001b[31m"
	reset  = "\u001b[0m"
)

const (
	errorPrefix   = bold + red + "ERROR" + reset + bold + ": " + reset
	warningPrefix = bold + yellow + "WARN" + reset + bold + ": " + reset
)

func main() {
	// Read the API key from an environment variable
	key := os.Getenv("APOD_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, warningPrefix+"'APOD_API_KEY' not set! Using 'DEMO_KEY'.")
		key = "DEMO_KEY"
	}

	apodResp := fetchApod(key)
	fmt.Println(apodResp.ApodRawResponse)
}
