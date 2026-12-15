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
	apodApiKey := os.Getenv("APOD_API_KEY")
	if apodApiKey == "" {
		fmt.Fprintln(os.Stderr, warningPrefix+"'APOD_API_KEY' not set! Using 'DEMO_KEY'.")
		apodApiKey = "DEMO_KEY"
	}

	bskyHandle := os.Getenv("BSKY_HANDLE")
	if bskyHandle == "" {
		fmt.Fprintln(os.Stderr, errorPrefix+"'BSKY_HANDLE' not set!")
		os.Exit(1)
	}

	bskyPassword := os.Getenv("BSKY_PASSWORD")
	if bskyPassword == "" {
		fmt.Fprintln(os.Stderr, errorPrefix+"'BSKY_PASSWORD' not set!")
		os.Exit(1)
	}

	apodResp := fetchApod(apodApiKey)
	fmt.Println(apodResp.ApodRawResponse)

	session := bskyLogin(BlueskyAppCredentials{Handle: bskyHandle, Password: bskyPassword})
	fmt.Println(session.Handle)
}
