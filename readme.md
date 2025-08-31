# scrape-course2note

**⚠️ Work in Progress: Just A tool for me to scrape course transcripts. Will Add AI API to turn transcript into md Notes**

A Go application to automate scraping course content and transcripts from Udemy,(will also Alison, Youtube) and save them as organized notes.

## Features

- Uses Chrome browser automation (via [chromedp](https://github.com/chromedp/chromedp)) to:
  - Log in to Udemy with a dedicated Chrome profile
  - Expand all course sections
  - Iterate through video lectures
  - Extract video links and transcripts
  - Save transcripts as text files, organized by course and lecture

- Modular code structure:
  - `cmd/scrape-course2note/main.go`: Main entry point
  - `internal/scraper/`: Scraping logic
  - `internal/storage/`: Storage utilities
  - `internal/summerizer/`: Summarization utilities

## Requirements

- Go 1.24+
- Chrome browser installed
- Udemy account and course access

## Setup

1. **Clone the repository:**
   ```sh
   git clone https://github.com/xWALL-ed/scrape-course2note.git
   cd scrape-course2note
   ```

2. **Install dependencies:**
   ```sh
   go mod tidy
   ```

3. **Create a Chrome automation profile:**
   - Run Chrome with a custom user data directory:
     ```
     chrome.exe --user-data-dir="C:\Temp\ChromeAutomationProfile"
     ```
   - Log in to Udemy and enroll in your target course.
   - Close Chrome.

4. **Configure your course URL:**
   - Edit `main.go` and set `baseURL` to your Udemy course's "learn" page.

## Usage

Run the scraper:

```sh
go run ./cmd/scrape-course2note/main.go
```

- The program will:
  - Use the Chrome automation profile to access Udemy
  - Scrape all video lectures and transcripts
  - Save transcripts in the `courses/` directory, organized by course and lecture

## Project Structure

```
cmd/
  scrape-course2note/
    main.go
internal/
  scraper/
    scraper.go
    scrapeLectures.go
    scrapeLectureLinks.go
    scraperTranscript.go
  storage/
    storage.go
  summerizer/
    summerizer.go
courses/
  <course-name>/
    <lecture-title>.txt
go.mod
go.sum
```

## Dependencies

- [chromedp](https://github.com/chromedp/chromedp) for browser automation
- [otiai10/copy](https://github.com/otiai10/copy) for profile management (optional)

## Notes

- For best results, use a dedicated Chrome profile for automation.
- Some Udemy content may require scrolling or interaction to load; the scraper handles this with waits and clicks.
- Transcripts are saved as plain text for easy review and study.
