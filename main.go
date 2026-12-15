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
	fmt.Println(apodResp.ApodRawResponse)

	session := bskyLogin(BlueskyAppCredentials{
		Handle:   env.BSKY_HANDLE,
		Password: env.BSKY_PASSWORD,
	})
	fmt.Println(session.Handle)

	imgBlob := uploadImage(session, apodResp.ImageBytes)
	createPost(session, apodResp.Title, apodResp.Alt, imgBlob)
}
