package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Session struct {
	AccessJwt string `json:"accessJwt"`
	Did       string `json:"did"`
	Handle    string `json:"handle"`
}

type BlueskyAppCredentials struct {
	Handle   string
	Password string
}

// Give the HTTP client a 30 seconds timeout
var client = &http.Client{Timeout: 30 * time.Second}

// Login to Bluesky
func bskyLogin(bskyCreds BlueskyAppCredentials) Session {
	// Converting the payload to a JSON
	payload, err := json.Marshal(map[string]string{
		"identifier": bskyCreds.Handle,
		"password":   bskyCreds.Password,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Error converting payload to JSON:", err)
		os.Exit(1)
	}

	// Sending a POST request with the JSON data
	res, err := client.Post(
		"https://bsky.social/xrpc/com.atproto.server.createSession",
		"application/json",
		bytes.NewReader(payload),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Request failed:", err)
		os.Exit(1)
	}
	defer res.Body.Close()

	// Checking if the response was successful
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, errorPrefix+"Login failed:", res.Status)
		os.Exit(1)
	}

	// Storing the response body as Session
	var session Session
	err = json.NewDecoder(res.Body).Decode(&session)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed decoding response:", err)
		os.Exit(1)
	}

	return session
}

// Upload the image to Bluesky
func uploadImage(session Session, imgBytes []byte) json.RawMessage {
	// Create a new requst which will later be sent
	req, err := http.NewRequest(
		"POST",
		"https://bsky.social/xrpc/com.atproto.repo.uploadBlob",
		bytes.NewReader(imgBytes),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to prepare request for image upload:", err)
		os.Exit(1)
	}

	// Add headers to the request
	req.Header.Set("Content-Type", "image/jpeg")
	req.Header.Set("Authorization", "Bearer "+session.AccessJwt)

	// Send the request
	res, err := client.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Image upload request failed:", err)
		os.Exit(1)
	}
	defer res.Body.Close()

	// Check for successful HHTP status
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, errorPrefix+"Image upload failed: ", res.Status)
		os.Exit(1)
	}

	// Decode the response to get the image blob
	var result struct {
		Blob json.RawMessage `json:"blob"`
	}
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to decode response:", err)
		os.Exit(1)
	}

	return result.Blob
}

type PostRef struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
}

// Function to send the post creation request
func postRecord(session Session, record map[string]any) PostRef {
	// Creating the payload for the request
	payload, err := json.Marshal(map[string]any{
		"repo":       session.Did,
		"collection": "app.bsky.feed.post",
		"record":     record,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to prepare payload for post creation:", err)
		os.Exit(1)
	}

	// Creating a new request
	req, err := http.NewRequest(
		"POST",
		"https://bsky.social/xrpc/com.atproto.repo.createRecord",
		bytes.NewReader(payload),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to prepare request for post creation:", err)
		os.Exit(1)
	}

	// Setting headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+session.AccessJwt)

	// Sending the request
	res, err := client.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to send request to create a post:", err)
		os.Exit(1)
	}
	defer res.Body.Close()

	// Checking for success status
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to create a post:", res.Status)
		os.Exit(1)
	}

	var ref PostRef
	err = json.NewDecoder(res.Body).Decode(&ref)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to decode upload response:", err)
		os.Exit(1)
	}

	return ref
}

// Function to create a post with image in Bluesky
func createImagePost(session Session, text, alt string, blob json.RawMessage) PostRef {
	// Creating actual data for the post
	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      text,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
		"embed": map[string]any{
			"$type": "app.bsky.embed.images",
			"images": []any{
				map[string]any{
					"alt":   alt,
					"image": blob,
				},
			},
		},
	}

	return postRecord(session, record)
}

// Function to create a post with video URL in Bluesky
func createVideoPost(session Session, text string) PostRef {
	// Creating actual data for the post
	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      text,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
	}

	return postRecord(session, record)
}

// Function to create a post with plain text in Bluesky
func createTextPost(session Session) PostRef {
	record := map[string]any{
		"$type": "app.bsky.feed.post",
		"text":  "Today's APOD cannot be displayed here. Please check the source.",
	}

	return postRecord(session, record)
}

// Function to create a reply to another post
func createReply(session Session, sourceUrl string, root, parent PostRef) PostRef {
	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      "Source: " + sourceUrl,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
		"reply": map[string]PostRef{
			"root":   root,
			"parent": parent,
		},
	}

	return postRecord(session, record)
}
