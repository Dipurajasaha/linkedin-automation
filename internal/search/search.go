package search

import (
	"fmt"
	"net/url"

	"github.com/go-rod/rod"
)

// RunSearch opens LinkedIn serch results page
func RunSearch(browser *rod.Browser, keyword, location string) error {

	encodedKeyword := url.QueryEscape(keyword)

	searchURL := fmt.Sprintf(
		"https://www.linkedin.com/search/results/people/?keyword=%s",
		encodedKeyword,
	)

	page := browser.MustPage(searchURL)
	page.MustWaitLoad()

	return nil
}