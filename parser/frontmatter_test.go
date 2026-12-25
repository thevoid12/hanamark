package parser

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestParseRssFlag(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name    string
		fm      map[string]any
		want    bool
		wantErr bool
	}{
		{"true", map[string]any{"rss": true}, true, false},
		{"false", map[string]any{"rss": false}, false, false},
		{"absent", map[string]any{"title": "x"}, false, false},
		{"string", map[string]any{"rss": "yes"}, false, true},
		{"number", map[string]any{"rss": 1}, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseRssFlag(ctx, "a/b.md", c.fm)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "a/b.md") {
				t.Errorf("error should name the file: %v", err)
			}
			if got != c.want {
				t.Errorf("got %v want %v", got, c.want)
			}
		})
	}
}

func TestParseRssUpdate(t *testing.T) {
	ctx := context.Background()
	created := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC)
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	d := func(m time.Month, day int) time.Time { return time.Date(2026, m, day, 0, 0, 0, 0, time.UTC) }

	cases := []struct {
		name    string
		fm      map[string]any
		updated time.Time
		want    time.Time
		wantErr bool
	}{
		{"absent", map[string]any{"title": "x"}, updated, time.Time{}, false},
		{"date string", map[string]any{"rss_update": "2026-02-01"}, updated, d(2, 1), false},
		{"date equal to created_on", map[string]any{"rss_update": "2026-01-10"}, updated, created, false},
		{"date before created_on", map[string]any{"rss_update": "2025-12-31"}, updated, time.Time{}, true},
		{"future date ignored", map[string]any{"rss_update": "2026-07-01"}, updated, time.Time{}, false},
		{"minus one follows updated", map[string]any{"rss_update": -1}, updated, updated, false},
		{"minus one as string", map[string]any{"rss_update": "-1"}, updated, updated, false},
		{"minus one but updated equals created", map[string]any{"rss_update": -1}, created, time.Time{}, false},
		{"other int", map[string]any{"rss_update": 5}, updated, time.Time{}, true},
		{"bad string", map[string]any{"rss_update": "soon"}, updated, time.Time{}, true},
		{"bool", map[string]any{"rss_update": true}, updated, time.Time{}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseRssUpdate(ctx, "a/b.md", c.fm, created, c.updated, now)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "a/b.md") {
				t.Errorf("error should name the file: %v", err)
			}
			if !got.Equal(c.want) {
				t.Errorf("got %v want %v", got, c.want)
			}
		})
	}
}
