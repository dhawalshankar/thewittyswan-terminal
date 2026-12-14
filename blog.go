// blog.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Post struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Section string `json:"section"`
	Date    string `json:"date"`
	Content string `json:"content"`
}

var (
	postsCache []Post
	postsMutex sync.RWMutex
)

const postsURL = "https://thewittyswan.space/posts.json"

var feedHTTPClient = &http.Client{Timeout: 8 * time.Second}

func fetchPosts() error {
	resp, err := feedHTTPClient.Get(postsURL)
	if err != nil {
		return fmt.Errorf("fetch blog feed: %w", err)
	}
	defer closeAndLog("blog feed response body", resp.Body)
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("fetch blog feed: HTTP %d", resp.StatusCode)
	}

	var posts []Post
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return fmt.Errorf("decode blog feed: %w", err)
	}

	postsMutex.Lock()
	postsCache = posts
	postsMutex.Unlock()
	return nil
}

func getPosts() []Post {
	postsMutex.RLock()
	defer postsMutex.RUnlock()
	return postsCache
}

func startBlogSync() {
	if err := fetchPosts(); err != nil {
		log.Printf("%v", err)
	}
	ticker := time.NewTicker(10 * time.Minute)
	go func() {
		for range ticker.C {
			if err := fetchPosts(); err != nil {
				log.Printf("%v", err)
			}
		}
	}()
}
