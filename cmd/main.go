package main

import (
	"fmt"
	"linkedin-automation/internal/browser"
)

func main(){
	fmt.Println("Launching browser...")

	b, err := browser.LaunchBrowser()
	if err != nil{
		panic(err)
	}

	fmt.Println("Browser launched successfully")

	// clone browsesr cleanly
	defer b.Close()

	select {}
}

