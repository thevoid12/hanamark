package parser

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	logs "hanamark/logger"
	"hanamark/model"
	"hanamark/util"
	"os"
	"strings"
	"time"

	"github.com/adrg/frontmatter"
)

// font matter is the text/meta data you write on top
// for example:
//
// ---
// title: "test"
// date: "2022-08-23"
// author: "vinod"
// description: "this is a test"
// tags: ["test", "test2"]
// ---
// able to add font matter makes the parser more powerful and dynamic
func ParseFrontMatter(ctx context.Context, FilePath string) (fm map[string]any, err error) {
	if FilePath == "" {
		return nil, errors.New("failed to parse frontmatter: file path is empty")
	}

	f, err := os.Open(FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s for frontmatter parsing: %w", FilePath, err)
	}
	fm = map[string]any{} // dynamic key/value map

	// Parse frontmatter into the map; rest contains Markdown without front matter
	_, err = frontmatter.Parse(f, &fm)
	if err != nil {
		return nil, err
	}

	lower := make(map[string]any, len(fm)) // pre-size: small win
	for k, v := range fm {
		lower[strings.ToLower(k)] = v
	}
	fm = lower
	return fm, nil
}

// we have to remove the frontmatter from the md else it will also be displayed along the html
func StripFrontMatter(ctx context.Context, data []byte) []byte {
	rest := data
	l := logs.GetLoggerctx(ctx)

	// skip leading blank/whitespace-only lines
	for {
		lineEnd := bytes.Index(rest, []byte("\n"))
		if lineEnd == -1 {
			return data
		}
		line := rest[:lineEnd]
		if len(bytes.TrimSpace(line)) == 0 {
			rest = rest[lineEnd+1:]
			continue
		}
		break
	}

	// check if first non-empty line is ---
	newlineIdx := bytes.Index(rest, []byte("\n"))
	if newlineIdx == -1 || !bytes.Equal(bytes.TrimSpace(rest[:newlineIdx]), []byte("---")) {
		return data
	}

	// remove opening line
	rest = rest[bytes.Index(rest, []byte("\n"))+1:]

	// look for closing ---
	for {
		lineEnd := bytes.Index(rest, []byte("\n"))
		if lineEnd == -1 {
			l.Sugar().Error("marformed front matter. Plese check the source markdown file")
			return data // malformed; do nothing
		}

		line := rest[:lineEnd]
		if bytes.Equal(bytes.TrimSpace(line), []byte("---")) {
			// return content after closing marker
			return rest[lineEnd+1:]
		}

		rest = rest[lineEnd+1:]
	}
}

// check for a paticular font matter type exist in fontmatter
// add the check into this whenever a new fontmatter key is added
// you can either provide the filepath or if you have the frontmatter if you have it already
func FrontMatterValidator(ctx context.Context, filePath string, fm map[string]any, fmKey model.FrontMatterKey) (isPresent bool, value any, err error) {
	if len(fm) == 0 {
		if filePath == "" {
			return false, nil, fmt.Errorf("cannot validate frontmatter key %s: both frontmatter map and file path are empty", fmKey)
		}
		fm, err = ParseFrontMatter(ctx, filePath)
		if err != nil {
			return false, nil, fmt.Errorf("failed to validate frontmatter: %w", err)
		}
	}
	v, ok := fm[strings.ToLower(string(fmKey))]
	if !ok {
		return false, nil, nil
	}
	return true, v, nil
}

// ParseRssFlag reads the page-level rss key. Absent means false.
// A value that is not a boolean is a build error naming the file.
func ParseRssFlag(ctx context.Context, path string, fm map[string]any) (bool, error) {
	isPresent, val, err := FrontMatterValidator(ctx, path, fm, model.RSS)
	if err != nil {
		return false, err
	}
	if !isPresent {
		return false, nil
	}
	b, ok := val.(bool)
	if !ok {
		return false, fmt.Errorf("rss value in frontmatter must be true or false, got %v for path: %s", val, path)
	}
	return b, nil
}

// ParseRssUpdate reads the page-level `rss_update` key and returns the effective update time.
// The zero time means the page is not re-announced.
//
//	absent             -> zero
//	a date             -> that date; before created_on is an error; a future date is ignored until that day
//	-1                 -> follows updatedOn (updated_on, else file mtime); zero if it is not after created_on
//	anything else      -> error naming the file
func ParseRssUpdate(ctx context.Context, path string, fm map[string]any, createdOn, updatedOn, now time.Time) (time.Time, error) {
	isPresent, val, err := FrontMatterValidator(ctx, path, fm, model.RSS_UPDATE)
	if err != nil {
		return time.Time{}, err
	}
	if !isPresent {
		return time.Time{}, nil
	}

	var date time.Time
	switch v := val.(type) {
	case int:
		if v != -1 {
			return time.Time{}, fmt.Errorf("rss_update must be a date or -1, got %d for path: %s", v, path)
		}
		if updatedOn.After(createdOn) {
			return updatedOn, nil
		}
		return time.Time{}, nil
	case string:
		if strings.TrimSpace(v) == "-1" {
			return ParseRssUpdate(ctx, path, map[string]any{string(model.RSS_UPDATE): -1}, createdOn, updatedOn, now)
		}
		date, err = util.ParseTimeFlexible(v)
		if err != nil {
			return time.Time{}, fmt.Errorf("rss_update must be a date or -1, got %q for path: %s", v, path)
		}
	case time.Time:
		date = v
	default:
		return time.Time{}, fmt.Errorf("rss_update must be a date or -1, got %v for path: %s", val, path)
	}

	if date.Before(createdOn) {
		return time.Time{}, fmt.Errorf("rss_update %s is before created_on %s for path: %s", date.Format("2006-01-02"), createdOn.Format("2006-01-02"), path)
	}
	if date.After(now) {
		return time.Time{}, nil // not announced until that day
	}
	return date, nil
}

// isRssUpdateAuto reports whether rss_update is set to -1 (int or string), i.e. follows the updated date.
func isRssUpdateAuto(fm map[string]any) bool {
	switch v := fm[strings.ToLower(string(model.RSS_UPDATE))].(type) {
	case int:
		return v == -1
	case string:
		return strings.TrimSpace(v) == "-1"
	}
	return false
}
