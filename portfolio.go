// portfolio.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Profile struct {
	Name      string   `json:"name"`
	Tagline   []string `json:"tagline"`
	Education string   `json:"education_short"`
	Location  string   `json:"location"`
	Summary   string   `json:"summary"`
}

type Education struct {
	Degree    string `json:"degree"`
	Institute string `json:"institute"`
	Duration  string `json:"duration"`
	Details   string `json:"details"`
}

type Experience struct {
	Role        string `json:"role"`
	Company     string `json:"company"`
	Duration    string `json:"duration"`
	Description string `json:"description"`
}

type Project struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Stack       []string `json:"stack"`
	Link        string   `json:"link"`
	Github      string   `json:"github"`
}

type Contact struct {
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Location string `json:"location"`
}

type GitHubProfile struct {
	Username string `json:"username"`
	URL      string `json:"url"`
}

type LeetCodeProfile struct {
	Username string `json:"username"`
	URL      string `json:"url"`
}

type LinkedInProfile struct {
	URL string `json:"url"`
}

type Profiles struct {
	GitHub   GitHubProfile   `json:"github"`
	LeetCode LeetCodeProfile `json:"leetcode"`
	LinkedIn LinkedInProfile `json:"linkedin"`
}

type TimelineEntry struct {
	Date  string `json:"date"`
	Event string `json:"event"`
}

type Achievement struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Year        string `json:"year"`
}

func (a *Achievement) UnmarshalJSON(data []byte) error {
	value := bytes.TrimSpace(data)
	if len(value) > 0 && value[0] == '"' {
		var title string
		if err := json.Unmarshal(value, &title); err != nil {
			return err
		}
		a.Title = title
		a.Description = ""
		a.Year = ""
		return nil
	}

	type achievementFields Achievement
	var fields achievementFields
	if err := json.Unmarshal(value, &fields); err != nil {
		return err
	}
	*a = Achievement(fields)
	return nil
}

type Resume struct {
	Summary string `json:"summary"`
	PDFURL  string `json:"pdf_url"`
}

type Portfolio struct {
	Profile      Profile         `json:"profile"`
	Education    []Education     `json:"education"`
	Experience   []Experience    `json:"experience"`
	Projects     []Project       `json:"projects"`
	Skills       []string        `json:"skills"`
	Contact      Contact         `json:"contact"`
	Profiles     Profiles        `json:"profiles"`
	Timeline     []TimelineEntry `json:"timeline"`
	Achievements []Achievement   `json:"achievements"`
	Resume       Resume          `json:"resume"`
}

var (
	portfolioCache Portfolio
	portfolioMutex sync.RWMutex
)

// Point this at wherever you host portfolio.json — a GitHub repo (raw URL)
// or your own site, exactly like postsURL in blog.go.
const portfolioURL = "https://thewittyswan.space/portfolio.json"

func fetchPortfolio() error {
	resp, err := feedHTTPClient.Get(portfolioURL)
	if err != nil {
		return fmt.Errorf("fetch portfolio feed: %w", err)
	}
	defer closeAndLog("portfolio feed response body", resp.Body)
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("fetch portfolio feed: HTTP %d", resp.StatusCode)
	}

	var p Portfolio
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return fmt.Errorf("decode portfolio feed: %w", err)
	}

	portfolioMutex.Lock()
	portfolioCache = p
	portfolioMutex.Unlock()
	return nil
}

func getPortfolio() Portfolio {
	portfolioMutex.RLock()
	defer portfolioMutex.RUnlock()
	return portfolioCache
}

func startPortfolioSync() {
	if err := fetchPortfolio(); err != nil {
		log.Printf("%v", err)
	}
	ticker := time.NewTicker(10 * time.Minute)
	go func() {
		for range ticker.C {
			if err := fetchPortfolio(); err != nil {
				log.Printf("%v", err)
			}
		}
	}()
}
