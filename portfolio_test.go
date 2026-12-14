package main

import (
	"encoding/json"
	"testing"
)

func TestPortfolioDecodesStringAndObjectAchievements(t *testing.T) {
	const payload = `{
		"resume": {
			"summary": "Portfolio summary",
			"pdf_url": "https://thewittyswan.space/resume"
		},
		"achievements": [
			"Selected for a program",
			{
				"title": "Competition finalist",
				"description": "Placed among finalists.",
				"year": "2026"
			}
		]
	}`

	var portfolio Portfolio
	if err := json.Unmarshal([]byte(payload), &portfolio); err != nil {
		t.Fatalf("decode portfolio: %v", err)
	}

	if got := portfolio.Resume.PDFURL; got != "https://thewittyswan.space/resume" {
		t.Errorf("resume PDF URL = %q", got)
	}
	if got := portfolio.Achievements[0].Title; got != "Selected for a program" {
		t.Errorf("string achievement title = %q", got)
	}
	if got := portfolio.Achievements[1]; got.Title != "Competition finalist" || got.Description != "Placed among finalists." || got.Year != "2026" {
		t.Errorf("object achievement = %#v", got)
	}
}

func TestHandleAchievementsFormatsStringEntries(t *testing.T) {
	portfolioMutex.Lock()
	original := portfolioCache
	portfolioCache = Portfolio{Achievements: []Achievement{{Title: "Selected for a program"}}}
	portfolioMutex.Unlock()
	t.Cleanup(func() {
		portfolioMutex.Lock()
		portfolioCache = original
		portfolioMutex.Unlock()
	})

	if got, want := handleAchievements(), "Selected for a program"; got != want {
		t.Errorf("handleAchievements() = %q, want %q", got, want)
	}
}

func TestHandleResumeDistinguishesUnavailablePortfolio(t *testing.T) {
	portfolioMutex.Lock()
	original := portfolioCache
	portfolioCache = Portfolio{}
	portfolioMutex.Unlock()
	t.Cleanup(func() {
		portfolioMutex.Lock()
		portfolioCache = original
		portfolioMutex.Unlock()
	})

	if got, want := handleResume([]string{"pdf"}), "portfolio data not loaded yet — type 'refresh' to retry"; got != want {
		t.Errorf("handleResume(pdf) = %q, want %q", got, want)
	}
}
