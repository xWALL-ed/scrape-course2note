package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	scraper "github.com/xWALL-ed/scrape-course2note/internal/scraper"
)

func main() {


	baseURL := "https://www.udemy.com/course/draft/4238318/learn/"

	courseTitle, lectures := scraper.ScrapeLectures(baseURL)
	rawNotes := scraper.ScrapeTranscripts(lectures)

	coursesDir := "courses"

	courseTitle = strings.ToLower(courseTitle)
    re := regexp.MustCompile(`[^a-z0-9]+`)
    courseTitle = re.ReplaceAllString(courseTitle, "-")
    courseTitle = strings.Trim(courseTitle, "-")

	coursePath := filepath.Join(coursesDir, courseTitle)
	err := os.MkdirAll(coursePath, os.ModePerm)
	if err != nil {
		fmt.Printf("Failed to create course directory: %v\n", err)
		return
	}

	for lectureTitle, transcript := range rawNotes {
		fileName := fmt.Sprintf("%s.txt", lectureTitle)
		filePath := filepath.Join(coursePath, fileName)
		err := os.WriteFile(filePath, []byte(transcript), 0644)
		if err != nil {
			fmt.Printf("Failed to write file %s: %v\n", fileName, err)
		}
	}

}