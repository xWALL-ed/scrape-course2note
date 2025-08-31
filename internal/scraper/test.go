package internal

import (
	"context"
	"fmt"
	"time"

	// "github.com/chromedp/chromedp"
)


func Test() {


	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	done := make(chan struct{})

	go func(ctx context.Context) {
		defer close(done)

		for i := 0; i < 5; i++ {
			select {
			case <-ctx.Done():
				fmt.Println("Goroutine timed out, returning early")
				return // stop and return
			default:
				fmt.Println("Working...", i)
				time.Sleep(10 * time.Second) // simulate work
			}
		}

		fmt.Println("Goroutine finished work")
	}(ctx)

	<-done
	fmt.Println("Main finished")
}
