package parser

import (
	"context"
	"hanamark/model"
	"testing"
)

func TestResolveRss(t *testing.T) {
	ctx := context.Background()
	idx := map[string]model.FrontMatter{
		"blogs":          {"rss": true},
		"blogs/off":      {"rss": false},
		"blogs/off/deep": {"title": "no rss key"},
		"blogs/off/on":   {"rss": true},
		"notes":          {"title": "x"},
		"badidx":         {"rss": "yes"},
	}
	page := func(fm map[string]any, rss bool) *model.PageMeta {
		return &model.PageMeta{FrontMatterMap: fm, Rss: rss}
	}
	plain := page(map[string]any{"title": "p"}, false)

	cases := []struct {
		name    string
		meta    *model.PageMeta
		folder  string
		want    bool
		wantErr bool
	}{
		{"page true beats folder false", page(map[string]any{"rss": true}, true), "blogs/off", true, false},
		{"page false beats folder true", page(map[string]any{"rss": false}, false), "blogs", false, false},
		{"folder true", plain, "blogs", true, false},
		{"child folder false beats parent true", plain, "blogs/off", false, false},
		{"child folder true beats parent false", plain, "blogs/off/on", true, false},
		{"folder without key inherits from parent", plain, "blogs/off/deep", false, false},
		{"no _index.md inherits from parent", plain, "blogs/unknown/sub", true, false},
		{"nothing sets rss", plain, "notes", false, false},
		{"root folder", plain, ".", false, false},
		{"invalid folder value", plain, "badidx", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := resolveRss(ctx, c.meta, c.folder, idx)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if got != c.want {
				t.Errorf("got %v want %v", got, c.want)
			}
		})
	}
}
