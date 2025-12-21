package search

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// RunSearch opens the LinkedIn people search page safely
func RunSearch(browser *rod.Browser, keyword, location string) (*rod.Page, error) {

	encodedKeyword := url.QueryEscape(keyword)
	encodedLocation := url.QueryEscape(location)

	searchURL := fmt.Sprintf(
		"https://www.linkedin.com/search/results/people/?keywords=%s&location=%s",
		encodedKeyword,
		encodedLocation,
	)

	page := browser.MustPage(searchURL).Timeout(15 * time.Second)

	// Trigger initial render (Rod-safe JS)
	page.MustEval(`() => window.scrollBy(0, 400)`)

	return page, nil
}

// ExtractProfiles extracts LinkedIn profile URLs without blocking
func ExtractProfiles(page *rod.Page) ([]string, error) {

	profileSet := make(map[string]struct{})
	profiles := []string{}

	// Scroll once more to load lazy content
	page.MustEval(`() => window.scrollBy(0, 900)`)

	// SHORT sleep to allow DOM paint (SPA-safe)
	time.Sleep(2 * time.Second)

	// Directly query profile links (NO MustElement)
	links, err := page.Elements(`a[href^="https://www.linkedin.com/in/"]`)
	if err != nil {
		return profiles, nil // return empty, do NOT panic
	}

	for _, link := range links {

		href, err := link.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		url := *href

		// Remove tracking params
		if idx := strings.Index(url, "?"); idx != -1 {
			url = url[:idx]
		}

		if _, exists := profileSet[url]; exists {
			continue
		}

		profileSet[url] = struct{}{}
		profiles = append(profiles, url)
	}

	return profiles, nil
}
