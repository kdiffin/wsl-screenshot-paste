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

// TODO: replace all println
// add the correct file extension (rn it just prints raw bits)

func main() {
	u, err := user.Current()
	if err != nil {
		fmt.Println("couldnt get os current user")
	}

	windowsScreenshotDirectory := "/mnt/c/Users/" + u.Username + "/Pictures/Screenshots"
	entries, err := os.ReadDir(windowsScreenshotDirectory)
	if err != nil {
		log.Printf("error reading entries in directory: %s", err.Error())
	}

	// loop over the entries, pick the entry with the windows default screenshot id and latest date
	var latestEntryTakenAt time.Time
	var latestEntryName string
	for _, entry := range entries {
		// esoteric go function
		when, _ := time.Parse("Screenshot 2006-01-02 150405.png", entry.Name())
		if when.After(latestEntryTakenAt) {
			latestEntryTakenAt = when
			latestEntryName = entry.Name()
		}
	}

	// loads it all into memory, no use of image.Image or something. just a quick script anyways
	pathToImg := windowsScreenshotDirectory + "/" + latestEntryName
	latestScreenshot, err := os.ReadFile(pathToImg)
	ext := filepath.Ext(pathToImg)

	err = os.MkdirAll("./imgs", 0o755)
	if err != nil {
		log.Println("error creating ./imgs directory: %w", err)
	}

	newScreenshotFilePath := "./imgs/" + "screenshot-" + QuickID() + ext
	err = os.WriteFile(newScreenshotFilePath, latestScreenshot, 0o644)
	if err != nil {
		log.Printf("error writing to file %s: %w", newScreenshotFilePath, err)
	}

	// image, err := os.ReadFile("/mnt/c/Users/")

	fmt.Println("file copied to", newScreenshotFilePath)

	if len(os.Args) <= 1 {
		fmt.Println("usage: wslsp <file-to-paste-screenshot-into>")
		os.Exit(1)
		return
	}

	destinationFile := os.Args[1]
	markdownImgText := fmt.Sprintf("![%s](%s)", newScreenshotFilePath, newScreenshotFilePath)
	err = appendFile(destinationFile, markdownImgText)
	if err != nil {
		log.Printf("error trying to append to file %s", err.Error())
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

// rand.Read fills in the bytes randomly. never gives an error.
// easy way to return a quick hexadecimal id in go
func QuickID() string {
	var dst [16]byte // 16 bytes = 32 hex characters
	_, _ = rand.Read(dst[:])
	return hex.EncodeToString(dst[:])
}
