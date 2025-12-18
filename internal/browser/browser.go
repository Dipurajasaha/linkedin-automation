package browser

import(
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func LaunchBrowser() (*rod.Browser, error){
	l := launcher.New().Headless(false)

	// launch chrome and get the DevTools URL
	url, err := l.Launch()
	if err != nil {
		return nil, err
	}

	// connect rod to the launcher
	browser := rod.New().ControlURL(url)

	//establish connecetion
	err = browser.Connect()
	if err != nil{
		return nil, err
	}

	return browser, nil
}