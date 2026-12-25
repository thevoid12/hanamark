package parser

import (
	"fmt"
	"github.com/gorilla/feeds"
	"github.com/spf13/viper"
	"hanamark/model"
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
