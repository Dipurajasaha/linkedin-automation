package search

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// ExtractProfiles extracts LinkedIn profile URLs safely
func ExtractProfiles(page *rod.Page) ([]string, error) {

	profiles := []string{}
	seen := make(map[string]struct{})

	links, _ := page.Elements(`a[href^="https://www.linkedin.com/in/"]`)

	for _, link := range links {

		href, err := link.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		u := *href
		if idx := strings.Index(u, "?"); idx != -1 {
			u = u[:idx]
		}

		if _, ok := seen[u]; ok {
			continue
		}

		seen[u] = struct{}{}
		profiles = append(profiles, u)
	}

	return profiles, nil
}

// PaginateByURL paginates LinkedIn search results using ONE page (no new windows)
func PaginateByURL(
	page *rod.Page,
	keyword string,
	location string,
	maxPages int,
) ([]string, error) {

	allProfiles := []string{}
	seen := make(map[string]struct{})

	for pageNum := 1; pageNum <= maxPages; pageNum++ {

		searchURL := fmt.Sprintf(
			"https://www.linkedin.com/search/results/people/?keywords=%s&location=%s&page=%d",
			url.QueryEscape(keyword),
			url.QueryEscape(location),
			pageNum,
		)

		// Reuse SAME tab
		page.MustNavigate(searchURL)
		time.Sleep(3 * time.Second)

		profiles, _ := ExtractProfiles(page)

		newFound := 0
		for _, p := range profiles {
			if _, ok := seen[p]; ok {
				continue
			}
			seen[p] = struct{}{}
			allProfiles = append(allProfiles, p)
			newFound++
		}

		// Stop when LinkedIn stops returning new profiles
		if newFound == 0 {
			break
		}
	}

	return allProfiles, nil
}
