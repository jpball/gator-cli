package rss

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// Fetches a feed from a given URL, and assuming nothing goes wrong, returns a RSSFeed struct.
func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	var err error

	// Generate the HTTP request with the provided context, so it can be cancelled if needed
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	// Adjust the request headers
	req.Header.Set("User-Agent", "Gator RSS Feed")

	// Perform the HTTP request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Now, convert the body data into an RSSFeed struct
	var newFeed RSSFeed
	err = xml.Unmarshal(bodyBytes, &newFeed)
	if err != nil {
		return nil, err
	}
	newFeed.Channel.Link = feedURL
	// Clean up the feed info
	newFeed.Channel.Description = html.UnescapeString(newFeed.Channel.Description)
	newFeed.Channel.Title = html.UnescapeString(newFeed.Channel.Title)
	// Clean up the feed items
	for i := range newFeed.Channel.Item {
		newFeed.Channel.Item[i].Title = html.UnescapeString(newFeed.Channel.Item[i].Title)
		newFeed.Channel.Item[i].Description = html.UnescapeString(newFeed.Channel.Item[i].Description)
	}

	return &newFeed, nil
}
