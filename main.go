package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/user"
)

// TODO: replace all println
// add the correct file extension (rn it just prints raw bits)
func main() {
	u, err := user.Current()
	if err != nil {
		fmt.Println("couldnt get os current user")
	}

	var windowsScreenshotDirectory string
	var latestScreenshot []byte
	windowsScreenshotDirectory = "/mnt/c/Users/" + u.Username + "/Pictures/Screenshots"

	// since this sorts by filename already, we can take the last element as the latest screenshot
	entries, err := os.ReadDir(windowsScreenshotDirectory)
	if err != nil {
		log.Println("error reading entries in directory: %w", err)
	}

	latestScreenshot, err = os.ReadFile(windowsScreenshotDirectory + "/" + entries[len(entries)-1].Name())

	err = os.MkdirAll("./imgs", 0o755)
	if err != nil {
		log.Println("error creating ./imgs directory: %w", err)
	}

	newScreenshotFileName := "./imgs/" + "screenshot " + QuickID()
	err = os.WriteFile(newScreenshotFileName, latestScreenshot, 0o644)
	if err != nil {
		log.Println("error writing to file %s: %w", newScreenshotFileName, err)
	}

	// image, err := os.ReadFile("/mnt/c/Users/")

	fmt.Println("file copied to", newScreenshotFileName)
}

// TODO: understand this
func QuickID() string {
	var dst [16]byte // 16 bytes = 32 hex characters
	_, _ = rand.Read(dst[:])
	return hex.EncodeToString(dst[:])
}
