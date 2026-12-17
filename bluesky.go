package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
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

type PostRef struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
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

	// Read the response stream
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to read response:", err)
		os.Exit(1)
	}

	// Checking if the response was successful
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, errorPrefix+"Login failed:", res.Status)
		fmt.Fprintln(os.Stderr, errorPrefix+"Response Body:", string(body))
		os.Exit(1)
	}

	// Storing the response body as Session
	var session Session
	if err := json.Unmarshal(body, &session); err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed decoding response:", err)
		os.Exit(1)
	}

	return session
}

// Upload the image to Bluesky
func uploadImage(session Session, imgBytes []byte) json.RawMessage {
	compressedImgBytes := compressImage(imgBytes)

	// Create a new requst which will later be sent
	req, err := http.NewRequest(
		"POST",
		"https://bsky.social/xrpc/com.atproto.repo.uploadBlob",
		bytes.NewReader(compressedImgBytes),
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

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to read response:", err)
		os.Exit(1)
	}

	// Check for successful HTTP status
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, errorPrefix+"Image upload failed:", res.Status, string(body))
		fmt.Fprintln(os.Stderr, errorPrefix+"Response Body:", string(body))
		os.Exit(1)
	}

	// Decode the response to get the image blob
	var result struct {
		Blob json.RawMessage `json:"blob"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to decode response:", err)
		os.Exit(1)
	}

	return result.Blob
}

// Send the post creation request
// Returns a reference to the newly created post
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

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to read response:", err)
		os.Exit(1)
	}

	// Checking for success status
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to create a post:", res.Status)
		fmt.Fprintln(os.Stderr, errorPrefix+"Response Body:", string(body))
		os.Exit(1)
	}

	var ref PostRef
	if err := json.Unmarshal(body, &ref); err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+"Failed to decode upload response:", err)
		os.Exit(1)
	}

	return ref
}

// Loops through the defined list of hashtags
// Adds each hashtag at the end of the text
// Returns new text with hashtags and the facets
func withTags(body string) (string, []map[string]any) {
	fixedTags := []string{"astronomy", "astrophotography", "apod"}

	// Add two new lines
	text := body + "\n\n"
	var facets []map[string]any

	for i, tag := range fixedTags {
		// Add a space if the tag is not the first one
		if i > 0 {
			text += " "
		}

		start := len(text)
		text += "#" + tag
		end := len(text)

		facets = append(facets, map[string]any{
			"index": map[string]int{
				"byteStart": start,
				"byteEnd":   end,
			},
			"features": []map[string]string{
				{
					"$type": "app.bsky.richtext.facet#tag",
					"tag":   tag,
				},
			},
		})
	}

	return text, facets
}

// Get faces for the links
func linkFacets(body string) []map[string]any {
	var facets []map[string]any

	var urlRe = regexp.MustCompile(`(?:^|\s)(https?://\S+)`)

	// Each m has the positions of the findings
	// m[0] & m[1] = starting and ending of the whole match
	// m[2] & m[3] = starting and ending of the first matched group
	for _, m := range urlRe.FindAllStringSubmatchIndex(body, -1) {
		start := m[2]
		// Trim the given character from the URL's end
		url := strings.TrimRight(body[start:m[3]], ".,;:!?")
		end := start + len(url)

		facets = append(facets, map[string]any{
			"index": map[string]any{
				"byteStart": start,
				"byteEnd":   end,
			},
			"features": []any{
				map[string]any{
					"$type": "app.bsky.richtext.facet#link",
					"uri":   url,
				},
			},
		})
	}

	return facets
}

// Create a post with image in Bluesky
func createImagePost(session Session, text, alt string, blob json.RawMessage) PostRef {
	text, facets := withTags(text)

	// Creating actual data for the post
	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      text,
		"facets":    facets,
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

// Create a post with video URL in Bluesky
func createVideoPost(session Session, text, mediaUrl string) PostRef {
	text += "\nURL: " + mediaUrl
	links := linkFacets(text)
	text, tagFacets := withTags(text)
	facets := append(links, tagFacets...)

	// Creating actual data for the post
	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      text,
		"facets":    facets,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
	}

	return postRecord(session, record)
}

// Create a post with plain text in Bluesky
func createTextPost(session Session) PostRef {
	text := "Today's APOD cannot be displayed here. Please check the source."
	text, facets := withTags(text)

	record := map[string]any{
		"$type":  "app.bsky.feed.post",
		"text":   text,
		"facets": facets,
	}

	return postRecord(session, record)
}

// Create a reply to another post
func createReply(session Session, sourceUrl string, root, parent PostRef) PostRef {
	text := "Source: " + sourceUrl
	facets := linkFacets(text)

	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      text,
		"facets":    facets,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
		"reply": map[string]PostRef{
			"root":   root,
			"parent": parent,
		},
	}

	return postRecord(session, record)
}
