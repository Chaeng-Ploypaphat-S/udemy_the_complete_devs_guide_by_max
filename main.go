package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"

	logrus "github.com/sirupsen/logrus"
)

func downloadFile(url string, ch chan<- string, wg *sync.WaitGroup) {
	defer wg.Done() // Decrement the counter when the function completes

	file, err := os.Create(url[strings.LastIndex(url, "/")+1:])
	if err != nil {
		ch <- fmt.Sprintf("Error creating file %s: %v", url, err)
		return
	}
	defer file.Close()

	// Download the content
	resp, err := http.Get(url)
	if err != nil {
		ch <- fmt.Sprintf("Error downloading file %s: %v", url, err)
		return
	}
	defer resp.Body.Close()

	// Copy the content to the file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		ch <- fmt.Sprintf("Error saving file %s: %v", url, err)
		return
	}

	ch <- fmt.Sprintf("Download %s successfully", url)
}

func main() {
	urls := []string{
		"https://getsamplefiles.com/download/zip/sample-1.zip",
		"https://getsamplefiles.com/download/zip/sample-2.zip",
		"https://getsamplefiles.com/download/zip/sample-3.zip",
	}

	// Channel to receive the download status
	ch := make(chan string)
	var wg sync.WaitGroup

	// Start downloading the files concurrently
	for _, url := range urls {
		wg.Add(1)
		go downloadFile(url, ch, &wg)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for msg := range ch {
		fmt.Println(msg)
	}

	log := logrus.New()
	log.SetLevel(logrus.InfoLevel)
	log.Info("This is an info message")
	log.Warn("This is a warning message")
}
