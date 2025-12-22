package messaging

import (
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// DetectAcceptedConnections detects profiles whose connection requests
// have already been accepted on LinkedIn.
func DetectAcceptedConnections(page *rod.Page) ([]string, error) {
	accepted := []string{}

	seen := make(map[string]struct{})

	// Navigate to LinkedIn connections page
	page.MustNavigate("https://www.linkedin.com/mynetwork/invite-connect/connections/")

	// Give LinkedIn time to load the SPA content
	time.Sleep(4 * time.Second)

	// Select all profile links that point to LinkedIn profiles
	links, _ := page.Elements(`a[href^="https://www.linkedin.com/in/"]`)

	for _, link := range links {

		// Extract href attribute
		href, err := link.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		url := *href
		// Remove tracking/query parameters from the URL
		// Example:
		// https://www.linkedin.com/in/username/?miniProfileUrn=...
		// becomes:
		// https://www.linkedin.com/in/username/
		if idx := strings.Index(url, "?"); idx != -1 {
			url = url[:idx]
		}

		// Skip if already processed (prevents duplicates)
		if _, ok := seen[url]; ok {
			continue
		}

		// Mark URL as seen
		seen[url] = struct{}{}

		// Add to accepted connections list
		accepted = append(accepted, url)
	}

	// Return all detected accepted connection profile URLs
	return accepted, nil
}
