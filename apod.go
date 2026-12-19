package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type ApodRawResponse struct {
	Title     string `json:"title"`
	Alt       string `json:"alt"`
	MediaUrl  string `json:"hdurl"`
	MediaType string `json:"media_type"`
	SourceUrl string `json:"url"`
}

type ApodUsableResponse struct {
	ApodRawResponse
	ImageBytes []byte
}

// Fetch APOD response from the API
func fetchApod(key string) ApodUsableResponse {
	url := "https://science.nasa.gov/wp-json/wp/v2/apod-basic?api_key=" + key

	// Give a 300 second timeout to the HTTP client
	client := &http.Client{Timeout: 300 * time.Second}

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
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to fetch APOD:", res.Status)
		fmt.Fprintln(os.Stderr, errorPrefix+"Response Body:", string(body))
		os.Exit(1)
	}

	// Decode the JSON response into structs
	var data []ApodRawResponse
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to decode JSON:", err)
		fmt.Fprintln(os.Stderr, errorPrefix+"Response Body:", string(body))
		os.Exit(1)
	}

	// Separate today's data
	dataToday := data[0]

	apodResponse := ApodUsableResponse{
		Title:     dataToday.Title,
		Alt:       pruneAlt(dataToday.Alt),
		MediaUrl:  dataToday.MediaUrl,
		MediaType: dataToday.MediaType,
		SourceUrl: dataToday.SourceUrl,
	}

	// If MediaType is image, populate the struct with ImageBytes
	if dataToday.MediaType == "image" {
		imgResp, err := http.Get(dataToday.MediaUrl)
		if err != nil {
			fmt.Fprintf(os.Stderr, errorPrefix+"Failed to fetch image: %v\n", err)
			os.Exit(1)
		}
		defer imgResp.Body.Close()

		responseBody, err := io.ReadAll(imgResp.Body)
		if err != nil {
			fmt.Fprintf(os.Stderr, errorPrefix+"Failed to get image bytes: %v\n", err)
			os.Exit(1)
		}

		if imgResp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "Failed to fetch image:", imgResp.Status)
			fmt.Fprintln(os.Stderr, "Response Body:", string(responseBody))
			os.Exit(1)
		}

		apodResponse.ImageBytes = responseBody
	}

	return apodResponse
}
