package parser

import (
	"context"
	"errors"
	"hanamark/model"
	"hanamark/util"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gorilla/feeds"
	"github.com/spf13/viper"
)

// "rss":{
//     "isRssEnabled":true,
//     "title":"void blog",
//     "link":"https://thisisvoid.in",
//     "authorName":"void",
//     "authorEmailID":"thevoidddd1@gmail.com"

//	},
//
// RSS base feed. which is added as part of config if enabled
//
// newest is the date of the newest item. It is used for pubDate and lastBuildDate so
// rebuilding without a change gives an identical feed. The zero time omits both elements.
func GetRssFeed(newest time.Time) (feed *feeds.Feed, err error) {
	isRssEnabled := viper.GetBool("rss.isRssEnabled")
	if !isRssEnabled {
		return nil, errors.New("rss not enabled in config")
	}
	link := viper.GetString("rss.link")
	if link == "" {
		return nil, errors.New("link of the root page of your blog is mandatory to config to setup rss")
	}
	//TODO: get these feed details from config
	feed = &feeds.Feed{
		Title: viper.GetString("rss.title"),
		Link:  &feeds.Link{Href: link},
		// Description: "discussion about tech, footie, photos",
		Author:  &feeds.Author{Name: viper.GetString("rss.authorName"), Email: viper.GetString("rss.authorEmailID")},
		Created: newest,
		Updated: newest,
	}

	return feed, nil
}

// SortAndLimitRss orders the merged candidates by feed date, newest first, and applies
// the limit once. A limit of 0 or below (missing or -1 in config) means no limit.
// Ties are broken by destination path so the output is deterministic.
func SortAndLimitRss(metaList []*model.PageMeta, limit int) []*model.PageMeta {
	sorted := make([]*model.PageMeta, len(metaList))
	copy(sorted, metaList)
	slices.SortStableFunc(sorted, func(a, b *model.PageMeta) int {
		// newest first; TODO(checkpoint 8): feed date (rss_update aware)
		if c := b.CreatedDate.Compare(a.CreatedDate); c != 0 {
			return c
		}
		return strings.Compare(a.DestPageDir, b.DestPageDir)
	})
	if limit > 0 && limit < len(sorted) {
		sorted = sorted[:limit]
	}
	return sorted
}

// newestRssDate returns the date of the newest item, or the zero time for an empty feed.
func newestRssDate(items []*feeds.Item) time.Time {
	var newest time.Time
	for _, it := range items {
		if it.Created.After(newest) {
			newest = it.Created
		}
	}
	return newest
}

// gets the list of files as rss formatted from the file meta. Expects the list to be sorted and limited already.
func GetRssFeedItems(metaList []*model.PageMeta) ([]*feeds.Item, error) {
	items := []*feeds.Item{}
	link := viper.GetString("rss.link")
	if link == "" {
		return nil, errors.New("link of the root page of your blog is mandatory to config to setup rss")
	}

	for _, meta := range metaList {
		joinedLink, err := util.JoinURL(link, util.CleanURLPath(meta.DestPageDir))
		if err != nil {
			return nil, err
		}
		items = append(items, &feeds.Item{
			Title: meta.PageTitle,
			Link: &feeds.Link{
				Href: joinedLink,
			},
			Author:      &feeds.Author{Name: viper.GetString("rss.authorName"), Email: viper.GetString("rss.authorEmailID")},
			Id:          joinedLink,
			Updated:     meta.UpdatedDate,
			Created:     meta.CreatedDate,
			Content:     meta.GenHtml,
			Description: meta.PageTitle, // TODO: we got to figure out a way to extract some subsection from the genetrated content
		})
	}

	return items, nil
}

func GenerateRss(ctx context.Context, feed *feeds.Feed) error {
	rss, err := feed.ToRss()
	if err != nil {
		return err
	}
	// TODO: get the rss path from the config and save the file
	destRootPath := viper.GetString("filepath.destHtmlDir")
	if destRootPath == "" {
		return errors.New("dest root path in config is empty")
	}
	opName := viper.GetString("rss.rssOutputName")
	if opName == "" {
		opName = "feed.xml"
	}
	if filepath.Ext(opName) != ".xml" {
		opName += ".xml"
	}
	return util.WriteIntoFile(ctx, rss, filepath.Join(destRootPath, opName))
}
