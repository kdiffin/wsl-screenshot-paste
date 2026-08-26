package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/user"
	"path/filepath"
	"time"
)

func main() {
	u, err := user.Current()
	if err != nil {
		log.Fatal("couldnt get os current user")
	}

	windowsScreenshotDirectory := filepath.Join("/mnt", "c", "users", u.Username, "Pictures", "Screenshots")

	entries, err := os.ReadDir(windowsScreenshotDirectory)
	if err != nil {
		log.Fatalf("error reading entries in directory: %s", err.Error())
	}

	// loop over the entries, pick the entry with the windows default screenshot id and latest date
	var latestEntryTakenAt time.Time
	var latestEntryName string
	for _, entry := range entries {
		// esoteric go function
		// how does this work?
		when, _ := time.Parse("Screenshot 2006-01-02 150405.png", entry.Name())
		if when.After(latestEntryTakenAt) {
			latestEntryTakenAt = when
			latestEntryName = entry.Name()
		}
	}

	// loads it all into memory, no use of image.Image or something. just a quick script anyways
	pathToImg := windowsScreenshotDirectory + "/" + latestEntryName
	latestScreenshot, err := os.ReadFile(pathToImg)
	if err != nil {
		log.Fatalf("error reading latest screenshot file: %s", err.Error())
	}
	ext := filepath.Ext(pathToImg)

	if len(os.Args) <= 1 {
		fmt.Fprintf(os.Stderr, "usage: wslsp <file-to-paste-screenshot-into>\n")
		os.Exit(1)
	}
	destinationFile := os.Args[1]
	screenshotDir := filepath.Dir(destinationFile)
	newScreenshotDir := filepath.Join(screenshotDir, "imgs")

	err = os.MkdirAll(newScreenshotDir, 0o755)
	if err != nil {
		log.Fatalf("error creating %s directory: %s", newScreenshotDir, err.Error())
	}

	newScreenshotFilePath := filepath.Join(newScreenshotDir, "screenshot-"+QuickID()+ext)
	err = os.WriteFile(newScreenshotFilePath, latestScreenshot, 0o644)
	if err != nil {
		log.Fatalf("error writing to file %s: %s", newScreenshotFilePath, err.Error())
	}

	fmt.Println("file copied to", newScreenshotFilePath)

	markdownImgText := fmt.Sprintf("![%s](%s)", newScreenshotFilePath, newScreenshotFilePath)
	err = appendFile(destinationFile, markdownImgText)
	if err != nil {
		log.Fatalf("error trying to append to file %s", err.Error())
	}

	fmt.Println("appended", markdownImgText, "to file", destinationFile)
}

func appendFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("error opening destination file: %s", err)
	}

	_, err = f.WriteString(text)
	if err != nil {
		return fmt.Errorf("error appending to file %s: %w", path, err)
	}

	return nil
}

// QuickID rand.Read fills in the bytes randomly. never gives an error.
// easy way to return a quick hexadecimal id in go
func QuickID() string {
	var dst [16]byte // 16 bytes = 32 hex characters
	_, _ = rand.Read(dst[:])
	return hex.EncodeToString(dst[:])
}
