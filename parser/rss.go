package parser

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"hanamark/model"
	"hanamark/util"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/template"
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

// rssFeedDate is the date the feed uses for a page: the rss_update date when the page
// is re-announced, else created_on.
func rssFeedDate(meta *model.PageMeta) time.Time {
	if !meta.RssUpdate.IsZero() {
		return meta.RssUpdate
	}
	return meta.CreatedDate
}

// rssTitleData is what rss.updateTitleFormat can use: {{.Title}} and {{.Date}}.
type rssTitleData struct {
	Title string
	Date  string
}

// rssItemTitle runs rss.updateTitleFormat (a go text/template) for re-announced pages.
// Plain pages keep their title unchanged.
func rssItemTitle(meta *model.PageMeta) (string, error) {
	if meta.RssUpdate.IsZero() {
		return meta.PageTitle, nil
	}
	format := viper.GetString("rss.updateTitleFormat")
	if format == "" {
		format = model.DefaultRssUpdateTitleFormat
	}
	// text/template on purpose: html/template would escape characters in the title
	tmpl, err := template.New("rssTitle").Option("missingkey=error").Parse(format)
	if err != nil {
		return "", fmt.Errorf("invalid rss.updateTitleFormat %q: %w", format, err)
	}
	var sb strings.Builder
	err = tmpl.Execute(&sb, rssTitleData{Title: meta.PageTitle, Date: rssUpdateDateString(meta)})
	if err != nil {
		return "", fmt.Errorf("invalid rss.updateTitleFormat %q: %w", format, err)
	}
	return sb.String(), nil
}

func rssUpdateDateString(meta *model.PageMeta) string {
	layout := viper.GetString("rss.updateDateFormat")
	if layout == "" {
		layout = model.DefaultRssUpdateDateFormat
	}
	return meta.RssUpdate.Format(layout)
}

// rssGuid returns the guid of an item and its isPermaLink value.
// Plain pages keep the url as guid (isPermaLink left unset, as before).
// Re-announced pages get <url>@<day>-<5 hex of sha1(url + update time)> with isPermaLink="false",
// so readers see a new item. The hash input is the effective update time (the rss_update date,
// or for -1 the updated time) in nanoseconds; the literal -1 is never hashed. The same
// inputs always give the same guid, so rebuilding with no change does not re-notify readers.
func rssGuid(meta *model.PageMeta, url string) (id, isPermaLink string) {
	if meta.RssUpdate.IsZero() {
		return url, ""
	}
	sum := sha1.Sum([]byte(url + strconv.FormatInt(meta.RssUpdate.UnixNano(), 10)))
	return fmt.Sprintf("%s@%s-%s", url, meta.RssUpdate.Format("2006-01-02"), hex.EncodeToString(sum[:])[:5]), "false"
}

// AutoRssUpdateWarnings lists every page in the feed that is re-announced through rss_update: -1,
// so a surprise update (for example a touched file) is visible before deploying.
func AutoRssUpdateWarnings(metaList []*model.PageMeta) []string {
	var lines []string
	for _, meta := range metaList {
		if meta.RssUpdate.IsZero() || !isRssUpdateAuto(meta.FrontMatterMap) {
			continue
		}
		lines = append(lines, fmt.Sprintf("rss: %s is re-announced by rss_update: -1, new date %s", meta.DestPageDir, rssUpdateDateString(meta)))
	}
	return lines
}

// SortAndLimitRss orders the merged candidates by feed date, newest first, and applies
// the limit once. A limit of 0 or below (missing or -1 in config) means no limit.
// Ties are broken by destination path so the output is deterministic.
func SortAndLimitRss(metaList []*model.PageMeta, limit int) []*model.PageMeta {
	sorted := make([]*model.PageMeta, len(metaList))
	copy(sorted, metaList)
	slices.SortStableFunc(sorted, func(a, b *model.PageMeta) int {
		// newest first by feed date
		if c := rssFeedDate(b).Compare(rssFeedDate(a)); c != 0 {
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
		description := meta.PageTitle // TODO: we got to figure out a way to extract some subsection from the genetrated content
		if !meta.RssUpdate.IsZero() {
			description = "Updated on " + rssUpdateDateString(meta) + ". " + meta.PageTitle
		}
		title, err := rssItemTitle(meta)
		if err != nil {
			return nil, err
		}
		guid, isPermaLink := rssGuid(meta, joinedLink)
		items = append(items, &feeds.Item{
			Title: title,
			Link: &feeds.Link{
				Href: joinedLink,
			},
			Author:      &feeds.Author{Name: viper.GetString("rss.authorName"), Email: viper.GetString("rss.authorEmailID")},
			Id:          guid,
			IsPermaLink: isPermaLink,
			Updated:     meta.UpdatedDate,
			Created:     rssFeedDate(meta),
			Content:     meta.GenHtml,
			Description: description,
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
