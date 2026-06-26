package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestArticleJSONRoundTrip(t *testing.T) {
	publishedAt := time.Date(2026, time.June, 26, 12, 34, 56, 0, time.UTC)
	article := Article{
		ID:          "article-1",
		SourceID:    "source-1",
		Title:       "Test Article",
		URL:         "https://example.com/articles/1",
		PublishedAt: publishedAt,
		Body:        "This is the article body.",
		Summary:     "",
	}

	data, err := json.Marshal(article)
	if err != nil {
		t.Fatalf("marshal article: %v", err)
	}
	if !strings.Contains(string(data), `"published_at":"2026-06-26T12:34:56Z"`) {
		t.Fatalf("published_at did not marshal as RFC3339: %s", data)
	}

	var got Article
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal article: %v", err)
	}

	if got.ID != article.ID {
		t.Errorf("ID = %q, want %q", got.ID, article.ID)
	}
	if got.SourceID != article.SourceID {
		t.Errorf("SourceID = %q, want %q", got.SourceID, article.SourceID)
	}
	if got.Title != article.Title {
		t.Errorf("Title = %q, want %q", got.Title, article.Title)
	}
	if got.URL != article.URL {
		t.Errorf("URL = %q, want %q", got.URL, article.URL)
	}
	if !got.PublishedAt.Equal(article.PublishedAt) {
		t.Errorf("PublishedAt = %s, want %s", got.PublishedAt.Format(time.RFC3339), article.PublishedAt.Format(time.RFC3339))
	}
	if got.Body != article.Body {
		t.Errorf("Body = %q, want %q", got.Body, article.Body)
	}
	if got.Summary != article.Summary {
		t.Errorf("Summary = %q, want %q", got.Summary, article.Summary)
	}
}
