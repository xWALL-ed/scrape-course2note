package internal

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)


func ScrapeTranscripts(urlList []string) map[string]string {

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("user-data-dir", "C:\\Temp\\ChromeAutomationProfile"),
	)...)
	defer cancelAlloc()

	parentCtx, cancelParent := chromedp.NewContext(allocCtx)
	defer cancelParent()

	transcriptMap := make(map[string]string)

	videoTitleExtract := `document.querySelector('.curriculum-item-link--curriculum-item--OVP5S[aria-current="true"]')?.querySelector('[data-purpose="item-title"]')?.textContent`
	transcriptToggleBtn := `
				if(document.querySelector('[data-purpose="transcript-toggle"]')?.getAttribute('aria-expanded') === 'false'){
					document.querySelector('[data-purpose="transcript-toggle"]')?.click()
				}
		`
	transcriptTextExtract := `Array.from(document.querySelectorAll(".transcript--cue-container--Vuwj6")).map(e => e.textContent)`
	
	for _, url := range urlList {

		var videoTitle string
		var transcriptTexts []string


		if err := chromedp.Run(parentCtx,
			chromedp.Navigate(url),
			chromedp.WaitReady("body", chromedp.ByQuery),
			chromedp.WaitReady(`.curriculum-item-link--curriculum-item--OVP5S[aria-current="true"]`, chromedp.ByQuery),
			chromedp.Evaluate(videoTitleExtract, &videoTitle),
			chromedp.WaitReady(`[data-purpose="transcript-toggle"]`, chromedp.ByQuery),
			chromedp.Evaluate(transcriptToggleBtn, nil),
			chromedp.WaitReady(".transcript--cue-container--Vuwj6", chromedp.ByQuery),
			chromedp.Sleep(500 * time.Millisecond),
			chromedp.Evaluate(transcriptTextExtract, &transcriptTexts),
			chromedp.Sleep(500 * time.Millisecond),
		); err != nil {
			fmt.Println("Error: ", err)
		}
		transcriptMap[videoTitle] = strings.Join(transcriptTexts, " ")

	}
	
	return transcriptMap
}
