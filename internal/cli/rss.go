package cli

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dylst/gator/internal/database"
	"github.com/google/uuid"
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

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	client := &http.Client{}
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &RSSFeed{}, err
	}
	req.Header.Set("User-Agent", "gator")
	res, err := client.Do(req)
	if err != nil {
		return &RSSFeed{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return &RSSFeed{}, err
	}

	var feed RSSFeed
	err = xml.Unmarshal(data, &feed)
	if err != nil {
		return &RSSFeed{}, err
	}

	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	 for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	 }

	return &feed, nil
}

func scrapeFeeds(s *State) error {
	/* 
	Get the next feed to fetch from the DB.
	Mark it as fetched.
	Fetch the feed using the URL (we already wrote this function)
	Iterate over the items in the feed and print their titles to the console.
	*/
	feed, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	markFeedFetchedParams := database.MarkFeedFetchedParams{
		ID: feed.ID,
		UpdatedAt: time.Now(),
	}
	err = s.Db.MarkFeedFetched(context.Background(), markFeedFetchedParams)
	if err != nil {
		return err
	}

	data, err := FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	current_time := time.Now()
	createPostParams := database.CreatePostParams{
		ID: uuid.New(),
		CreatedAt: current_time,
		UpdatedAt: current_time,
		Title: data.Channel.Title,
		Url: feed.Url,
		Description: data.Channel.Description,
		PublishedAt: feed.CreatedAt,
		FeedID: feed.ID,
	}

	_, err = s.Db.CreatePost(context.Background(), createPostParams)
	if err != nil && !strings.Contains(err.Error(), "duplicate key") {
		return err
	}

	fmt.Println("post successfully created")

	// for _, item := range data.Channel.Item {
	// 	fmt.Println(item)
	// }
	return nil
}