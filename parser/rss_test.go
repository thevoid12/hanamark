package parser

import (
	"fmt"
	"github.com/gorilla/feeds"
	"github.com/spf13/viper"
	"hanamark/model"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestSortAndLimitRss(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var metas []*model.PageMeta
	// two sections of 12 posts each, interleaved dates
	for i := 0; i < 12; i++ {
		metas = append(metas,
			&model.PageMeta{DestPageDir: fmt.Sprintf("a/%02d.html", i), CreatedDate: base.AddDate(0, 0, i*2)},
			&model.PageMeta{DestPageDir: fmt.Sprintf("b/%02d.html", i), CreatedDate: base.AddDate(0, 0, i*2+1)},
		)
	}

	got := SortAndLimitRss(metas, 10)
	if len(got) != 10 {
		t.Fatalf("got %d items, want 10", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i].CreatedDate.After(got[i-1].CreatedDate) {
			t.Errorf("not newest first at %d", i)
		}
	}
	if got[0].DestPageDir != "b/11.html" || got[9].DestPageDir != "a/07.html" {
		t.Errorf("unexpected window: first %s last %s", got[0].DestPageDir, got[9].DestPageDir)
	}

	for _, limit := range []int{0, -1, 100} {
		if n := len(SortAndLimitRss(metas, limit)); n != 24 {
			t.Errorf("limit %d: got %d items, want 24", limit, n)
		}
	}
	if len(SortAndLimitRss(nil, 10)) != 0 {
		t.Error("empty input should give empty output")
	}
	if metas[0].DestPageDir != "a/00.html" {
		t.Error("input slice must not be reordered")
	}
}

func TestSortAndLimitRssTieBreak(t *testing.T) {
	d := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	got := SortAndLimitRss([]*model.PageMeta{
		{DestPageDir: "z.html", CreatedDate: d},
		{DestPageDir: "a.html", CreatedDate: d},
	}, 0)
	if got[0].DestPageDir != "a.html" {
		t.Errorf("ties should sort by path, got %s first", got[0].DestPageDir)
	}
}

func TestGetRssFeedEmptyAndLastBuildDate(t *testing.T) {
	viper.Set("rss.isRssEnabled", true)
	viper.Set("rss.link", "https://example.com")
	defer viper.Reset()

	// empty feed is valid xml and has no build date
	feed, err := GetRssFeed(newestRssDate(nil))
	if err != nil {
		t.Fatal(err)
	}
	out, err := feed.ToRss()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<channel>") || strings.Contains(out, "<item>") || strings.Contains(out, "lastBuildDate") {
		t.Errorf("unexpected empty feed:\n%s", out)
	}

	// lastBuildDate is the newest item date, never the build time
	d1 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 5, 9, 0, 0, 0, 0, time.UTC)
	items := []*feeds.Item{{Created: d1}, {Created: d2}}
	feed, err = GetRssFeed(newestRssDate(items))
	if err != nil {
		t.Fatal(err)
	}
	out, _ = feed.ToRss()
	if !strings.Contains(out, "<lastBuildDate>Sat, 09 May 2026") {
		t.Errorf("lastBuildDate should be newest item date:\n%s", out)
	}
}

func TestGetRssFeedItemsUpdatedAndPlain(t *testing.T) {
	viper.Set("rss.link", "https://example.com")
	viper.Set("rss.authorName", "void")
	defer viper.Reset()

	created := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	update := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	plain := &model.PageMeta{PageTitle: "Plain", DestPageDir: "blogs/plain.html", CreatedDate: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), GenHtml: "<p>plain</p>"}
	updated := &model.PageMeta{PageTitle: "Old post", DestPageDir: "blogs/old.html", CreatedDate: created, RssUpdate: update, GenHtml: "<p>full body</p>"}

	sorted := SortAndLimitRss([]*model.PageMeta{plain, updated}, 0)
	if sorted[0] != updated {
		t.Fatal("updated post should sort by its update date, so it comes first")
	}
	items, err := GetRssFeedItems(sorted)
	if err != nil {
		t.Fatal(err)
	}

	u, p := items[0], items[1]
	if u.Title != "[updated: 2026-04-02] Old post" {
		t.Errorf("updated title = %q", u.Title)
	}
	if !u.Created.Equal(update) {
		t.Errorf("updated feed date = %v, want %v", u.Created, update)
	}
	if u.Description != "Updated on 2026-04-02. Old post" {
		t.Errorf("updated description = %q", u.Description)
	}
	if u.Content != "<p>full body</p>" || u.Link.Href != "https://example.com/blogs/old" {
		t.Errorf("body or link wrong: %q %q", u.Content, u.Link.Href)
	}
	if p.Title != "Plain" || p.Description != "Plain" || !p.Created.Equal(plain.CreatedDate) {
		t.Errorf("plain item changed: %+v", p)
	}

	// config overrides
	viper.Set("rss.updateTitleFormat", "{{.Title}} (edited {{.Date}})")
	viper.Set("rss.updateDateFormat", "02 Jan 2006")
	items, _ = GetRssFeedItems([]*model.PageMeta{updated})
	if items[0].Title != "Old post (edited 02 Apr 2026)" {
		t.Errorf("custom title = %q", items[0].Title)
	}

	// special characters in the title are not escaped
	amp := &model.PageMeta{PageTitle: "Q&A <draft>", DestPageDir: "x.html", RssUpdate: update}
	items, _ = GetRssFeedItems([]*model.PageMeta{amp})
	if items[0].Title != "Q&A <draft> (edited 02 Apr 2026)" {
		t.Errorf("title was altered: %q", items[0].Title)
	}

	// broken template and unknown field are build errors
	for _, bad := range []string{"{{.Title", "{{.Nope}}"} {
		viper.Set("rss.updateTitleFormat", bad)
		if _, err := GetRssFeedItems([]*model.PageMeta{updated}); err == nil {
			t.Errorf("format %q should fail", bad)
		}
	}
}

func TestRssGuid(t *testing.T) {
	viper.Set("rss.isRssEnabled", true)
	viper.Set("rss.link", "https://example.com")
	defer viper.Reset()

	created := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	update := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	mk := func(u time.Time) *model.PageMeta {
		return &model.PageMeta{PageTitle: "P", DestPageDir: "blogs/p.html", CreatedDate: created, RssUpdate: u}
	}
	guidOf := func(m *model.PageMeta) (string, string) {
		items, err := GetRssFeedItems([]*model.PageMeta{m})
		if err != nil {
			t.Fatal(err)
		}
		return items[0].Id, items[0].IsPermaLink
	}

	// plain item: guid is the url, isPermaLink untouched, link is the url
	id, perma := guidOf(mk(time.Time{}))
	if id != "https://example.com/blogs/p" || perma != "" {
		t.Errorf("plain guid = %q %q", id, perma)
	}

	// updated item: url@day-5hex, isPermaLink false, link stays clean
	id1, perma := guidOf(mk(update))
	if !regexp.MustCompile(`^https://example\.com/blogs/p@2026-04-02-[0-9a-f]{5}$`).MatchString(id1) || perma != "false" {
		t.Errorf("updated guid = %q %q", id1, perma)
	}
	items, _ := GetRssFeedItems([]*model.PageMeta{mk(update)})
	if items[0].Link.Href != "https://example.com/blogs/p" {
		t.Errorf("link = %q", items[0].Link.Href)
	}

	// same input twice: identical guid
	id2, _ := guidOf(mk(update))
	if id1 != id2 {
		t.Errorf("guid not deterministic: %q vs %q", id1, id2)
	}

	// a touched file (updated time changes, even within the same day): guid changes
	id3, _ := guidOf(mk(update.Add(time.Second)))
	if id3 == id1 {
		t.Error("guid should change when the update time changes")
	}

	// the feed xml carries isPermaLink="false"
	feed, err := GetRssFeed(update)
	if err != nil {
		t.Fatal(err)
	}
	feed.Items = items
	out, _ := feed.ToRss()
	if !strings.Contains(out, `isPermaLink="false"`) {
		t.Errorf("xml missing isPermaLink:\n%s", out)
	}
}

func TestAutoRssUpdateWarnings(t *testing.T) {
	defer viper.Reset()
	update := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	got := AutoRssUpdateWarnings([]*model.PageMeta{
		{DestPageDir: "blogs/auto.html", RssUpdate: update, FrontMatterMap: map[string]any{"rss_update": -1}},
		{DestPageDir: "blogs/explicit.html", RssUpdate: update, FrontMatterMap: map[string]any{"rss_update": "2026-04-02"}},
		{DestPageDir: "blogs/plain.html"},
	})
	want := "rss: blogs/auto.html is re-announced by rss_update: -1, new date 2026-04-02"
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %q", got)
	}
}

func TestIsRssUpdateAuto(t *testing.T) {
	if !isRssUpdateAuto(map[string]any{"rss_update": -1}) || !isRssUpdateAuto(map[string]any{"rss_update": "-1"}) {
		t.Error("-1 should be auto")
	}
	if isRssUpdateAuto(map[string]any{"rss_update": "2026-04-02"}) || isRssUpdateAuto(map[string]any{}) {
		t.Error("explicit date or absent should not be auto")
	}
}
