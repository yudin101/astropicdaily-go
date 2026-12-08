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
	Date        string `json:"date"`
	Title       string `json:"title"`
	MediaType   string `json:"media_type"`
	Explanation string `json:"explanation"`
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

func main() {
	// Give a 15 second timeout to the HTTP client
	client := &http.Client{Timeout: 15 * time.Second}

	// Read the API key from an environment variable
	key := os.Getenv("APOD_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, bold+yellow+"WARN"+reset+": APOD_API_KEY not set! Using DEMO_KEY")
		key = "DEMO_KEY"
	}

	url := "https://science.nasa.gov/wp-json/wp/v2/apod-basic?api_key=" + key

	// Fetch the API response
	res, err := client.Get(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Request failed:", err)
		os.Exit(1)
	}
	defer res.Body.Close()

	// Read the response stream
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to read response:", err)
		os.Exit(1)
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		fmt.Fprintf(os.Stderr, "HTTP Error: %s\nResponse Content: %s\n", res.Status, body)
		os.Exit(1)
	}

	// Decode the JSON response into structs
	var data []ApodResponse
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to decode JSON: %v\nRaw response: %s", err, body)
		os.Exit(1)
	}

	// Separate today's data
	dataToday := data[0]
	responseDate := dataToday.Date
	sourceUrl := dataToday.Url
	responseTitle := dataToday.Title
	mediaType := dataToday.MediaType

	fmt.Println(responseDate)
	fmt.Println(sourceUrl)
	fmt.Println(responseTitle)
	fmt.Println(mediaType)
}
