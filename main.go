package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type ApodResponse struct {
	Title       string `json:"title"`
	MediaType   string `json:"media_type"`
	Alt         string `json:"alt"`
	Url         string `json:"url"`
	HdUrl       string `json:"hdurl"`
}

const (
	bold   = "\u001b[1m"
	yellow = "\u001b[33m"
	red    = "\u001b[31m"
	reset  = "\u001b[0m"
)

const (
	errorPrefix = bold+red+"ERROR"+reset+": "
	warningPrefix = bold+yellow+"WARN"+reset+": "
)

func main() {
	// Give a 15 second timeout to the HTTP client
	client := &http.Client{Timeout: 15 * time.Second}

	// Read the API key from an environment variable
	key := os.Getenv("APOD_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, warningPrefix+"APOD_API_KEY not set! Using DEMO_KEY")
		key = "DEMO_KEY"
	}

	url := "https://science.nasa.gov/wp-json/wp/v2/apod-basic?api_key=" + key

	// Fetch the API response
	res, err := client.Get(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Request failed:", err)
		os.Exit(1)
	}
	defer res.Body.Close()

	// Read the response stream
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to read response:", err)
		os.Exit(1)
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		fmt.Fprintf(os.Stderr, errorPrefix+"HTTP Error: %s\nResponse Content: %s\n", res.Status, body)
		os.Exit(1)
	}

	// Decode the JSON response into structs
	var data []ApodResponse
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Fprintf(os.Stderr, errorPrefix+"Failed to decode JSON: %v\nRaw response: %s", err, body)
		os.Exit(1)
	}

	// Separate today's data
	dataToday := data[0]
	sourceUrl := dataToday.Url
	hdUrl := dataToday.HdUrl
	responseTitle := dataToday.Title
	mediaType := dataToday.MediaType
	alt := dataToday.Alt

	fmt.Println(sourceUrl)
	fmt.Println(hdUrl)
	fmt.Println(responseTitle)
	fmt.Println(mediaType)
	fmt.Println(alt)
}
