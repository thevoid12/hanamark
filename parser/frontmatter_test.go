package parser

import (
	"context"
	"strings"
	"testing"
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
