package main

import (
	"fmt"
	"linkedin-automation/internal/browser"
)

func main() {

	fmt.Println("Launching browser...")

	b, err := browser.LaunchBrowser()
	if err != nil {
		panic(err)
	}

	fmt.Println("Browser launched successfully")

	// CORRECT API: create a visible page
	page := b.MustPage("https://www.google.com")

	_ = page // silence unused warning if any

	// BLOCK so browser stays open
	select {}
}