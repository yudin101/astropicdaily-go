package main

import (
	"fmt"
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
	env := getEnvVars()

	apodResp := fetchApod(env.APOD_API_KEY)
	fmt.Println("APOD Fetched!")

	session := bskyLogin(BlueskyAppCredentials{
		Handle:   env.BSKY_HANDLE,
		Password: env.BSKY_PASSWORD,
	})
	fmt.Println("Logged in to Bluesky!")

	var parent PostRef
	switch apodResp.MediaType {
	case "image":
		imgBlob := uploadImage(session, apodResp.ImageBytes)
		parent = createImagePost(session, apodResp.Title, apodResp.Alt, imgBlob)
	case "video":
		textForVideo := apodResp.Title + "\n" + "URL: " + apodResp.MediaUrl
		parent = createVideoPost(session, textForVideo)
	default:
		parent = createTextPost(session)
	}
	fmt.Println("Post Created!")

	createReply(session, apodResp.SourceUrl, parent, parent)
	fmt.Println("Reply Created!")
}
