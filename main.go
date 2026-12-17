package main

import (
	"fmt"
)

const (
	bold   = "\u001b[1m"
	red    = "\u001b[31m"
	green  = "\u001b[32m"
	yellow = "\u001b[33m"
	reset  = "\u001b[0m"
)

// Log prefixes
const (
	successPrefix = bold + green + "SUCCESS" + reset + bold + ": " + reset
	warningPrefix = bold + yellow + "WARNING" + reset + bold + ": " + reset
	errorPrefix   = bold + red + "ERROR" + reset + bold + ": " + reset
)

func main() {
	// Get the environment variables
	env := getEnvVars()

	// Fetch APOD from the API
	apodResp := fetchApod(env.APOD_API_KEY)
	fmt.Println(successPrefix + "APOD Fetched!")

	// Login to Bluesky and store the session
	session := bskyLogin(BlueskyAppCredentials{
		Handle:   env.BSKY_HANDLE,
		Password: env.BSKY_PASSWORD,
	})
	fmt.Println(successPrefix + "Logged in to Bluesky!")

	var parent PostRef

	// Post differnt content according to the received MediaType
	switch apodResp.MediaType {
	case "image":
		imgBlob := uploadImage(session, apodResp.ImageBytes)
		parent = createImagePost(session, apodResp.Title, apodResp.Alt, imgBlob)
	case "video":
		parent = createVideoPost(session, apodResp.Title, apodResp.MediaUrl)
	default:
		parent = createTextPost(session)
	}
	fmt.Println(successPrefix + "Post Created!")

	// Send a reply to the latest post
	createReply(session, apodResp.SourceUrl, parent, parent)
	fmt.Println(successPrefix + "Reply Created!")
}
