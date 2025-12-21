package main

import (
	"fmt"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
)

func main() {

	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		panic(err)
	}

	fmt.Println("config loaded")

	b, err := browser.LaunchBrowser()
	if err != nil {
		panic(err)
	}

	_ = cfg
	_ = b

	select {}
}