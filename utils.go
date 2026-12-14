package main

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
