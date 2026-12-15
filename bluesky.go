package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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
	res, err := http.Post(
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
