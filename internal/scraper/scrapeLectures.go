package internal

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

func ScrapeLectures(baseURL string) (string, []string) {

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("user-data-dir", "C:\\Temp\\ChromeAutomationProfile"),
	)...)
	defer cancelAlloc()

	parentCtx, cancelParent := chromedp.NewContext(allocCtx)
	defer cancelParent()

	unCollapseCourseContent := `
		       document.querySelectorAll('.accordion-panel-module--panel--Eb0it.section--section--yXfqc').forEach(e => {
			       if(e.querySelector("span")?.getAttribute("data-checked") !== "checked"){
				       e.querySelector("div").click()
			       }
		       } )
	   `
	courseTitle := ""
	videoLinks := []string{}

	var itemCount int
	countJS := `document.querySelectorAll('.curriculum-item-link--curriculum-item--OVP5S').length`
	
	// go to base url
	if err := chromedp.Run(parentCtx,
		chromedp.Navigate(baseURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.WaitReady(`.accordion-panel-module--panel--Eb0it.section--section--yXfqc`, chromedp.ByQuery),
		chromedp.Title(&courseTitle),
		chromedp.Evaluate(unCollapseCourseContent, nil),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.Evaluate(countJS, &itemCount),
	); err != nil {
		fmt.Println("Error: ", err)
		return "",[]string{}
	}

	for i := 0; i < itemCount; i++ {
		
		videoLink := ""
		// check if video
		isVideoJS := `(() => {
		       const el = document.querySelectorAll('.curriculum-item-link--curriculum-item--OVP5S')[` + fmt.Sprint(i) + `];
		       return el?.querySelectorAll("svg use")[1]?.getAttribute("xlink:href") === "#icon-video";
	       })();`
		var isVideo bool
		err := chromedp.Run(parentCtx,
			chromedp.Evaluate(unCollapseCourseContent, nil),
			chromedp.Sleep(500*time.Millisecond),
			chromedp.Evaluate(isVideoJS, &isVideo),
		)
		if err != nil || !isVideo {
			fmt.Println("Error: Item", i, err)
			continue
		}


		// click video, get link
		clickSel := `
			(() => {
		       const el = document.querySelectorAll('.curriculum-item-link--curriculum-item--OVP5S')[` + fmt.Sprint(i) + `];
		       el.querySelector('[data-purpose="item-title"]').click();
	       })();
		`
		if err := chromedp.Run(parentCtx,
			chromedp.Evaluate(clickSel, nil),
			chromedp.Sleep(1*time.Second),
			chromedp.Location(&videoLink),
		); err != nil {
			fmt.Println("Error clicking item", i, ":", err)
			continue
		}

		if videoLink != "" {
			videoLinks = append(videoLinks, videoLink)
		}

	}
	return courseTitle, videoLinks
}
