package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"os"
)

type EnvironmentVariables struct {
	APOD_API_KEY  string
	BSKY_HANDLE   string
	BSKY_PASSWORD string
}

// Read and return the necessary environment variables
func getEnvVars() EnvironmentVariables {
	// APOD API Key
	apodApiKey := os.Getenv("APOD_API_KEY")
	if apodApiKey == "" {
		fmt.Fprintln(os.Stderr, warningPrefix+"'APOD_API_KEY' not set! Using 'DEMO_KEY'.")
		apodApiKey = "DEMO_KEY"
	}

	// Bluesky Handle
	bskyHandle := os.Getenv("BSKY_HANDLE")
	if bskyHandle == "" {
		fmt.Fprintln(os.Stderr, errorPrefix+"'BSKY_HANDLE' not set!")
		os.Exit(1)
	}

	// Bluesky Password
	bskyPassword := os.Getenv("BSKY_PASSWORD")
	if bskyPassword == "" {
		fmt.Fprintln(os.Stderr, errorPrefix+"'BSKY_PASSWORD' not set!")
		os.Exit(1)
	}

	envVars := EnvironmentVariables{
		APOD_API_KEY:  apodApiKey,
		BSKY_HANDLE:   bskyHandle,
		BSKY_PASSWORD: bskyPassword,
	}

	return envVars
}

// Handle Bluesky's 2000 character limit for alt text
func pruneAlt(originalText string) string {
	const BLUESKY_ALT_TEXT_LIMIT = 2000

	if len(originalText) > BLUESKY_ALT_TEXT_LIMIT {
		moreOnSourceText := " [MORE ON THE WEBSITE]"
		originalText = originalText[:len(originalText)-len(moreOnSourceText)]
		originalText += moreOnSourceText
	}

	return originalText
}

// Compress the image received from the APOD API to max of 2 MB
// Returns as it is is under the size limit
// Keeps decreasing quality by 10 until size limit satisfies
func compressImage(imgBytes []byte) []byte {
	const maxSize = 2000000

	if len(imgBytes) <= maxSize {
		return imgBytes
	}

	// Decoding the image bytes (bytes to pixel)
	img, _, err := image.Decode(bytes.NewBuffer(imgBytes))
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Image larger than 2 MB. Error decoding image.")
		os.Exit(1)
	}

	for quality := 60; quality >= 10; quality -= 10 {
		// Encoding the pixels back to bytes with a decreased quality
		var buf bytes.Buffer
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
		if err != nil {
			fmt.Fprintln(os.Stderr, errorPrefix+"Image larger than 2 MB. Error encoding image.")
			os.Exit(1)
		}

		if buf.Len() <= maxSize {
			return buf.Bytes()
		}
	}

	fmt.Fprintln(os.Stderr, errorPrefix+"Failed to compress the image below size limit")
	os.Exit(1)
	return nil
}

// Use this directly instead of checking for HTTP OK everywhere
func statusErrorHandler(statusCode int, message string, responseBody []byte) {
	if statusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, errorPrefix+message+":", statusCode)
		fmt.Fprintln(os.Stderr, errorPrefix+"Response Body:", string(responseBody))
		os.Exit(1)
	}
}
