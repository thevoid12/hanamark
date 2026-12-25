package parser

import (
	"context"
	"fmt"
	"hanamark/model"
	"path/filepath"
)

// resolveRss decides whether a page goes into the rss feed.
// It walks from the page up to the root: the first level that has an `rss` key wins.
//
//	page > _index.md of its own folder > _index.md of each parent folder > false
//
// folder is the page's source folder relative to the source root ("." for the root).
// indexFmMap is keyed by the same relative folder names.
func resolveRss(ctx context.Context, meta *model.PageMeta, folder string, indexFmMap map[string]model.FrontMatter) (bool, error) {
	if present, _, err := FrontMatterValidator(ctx, "", meta.FrontMatterMap, model.RSS); err == nil && present {
		return meta.Rss, nil
	}

	dir := filepath.Clean(folder)
	for {
		if fm, ok := indexFmMap[dir]; ok {
			present, val, err := FrontMatterValidator(ctx, "", fm, model.RSS)
			if err != nil {
				return false, err
			}
			if present {
				b, isBool := val.(bool)
				if !isBool {
					return false, fmt.Errorf("rss value in frontmatter must be true or false, got %v for _index.md in folder: %s", val, dir)
				}
				return b, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir || dir == "." {
			return false, nil
		}
		dir = parent
	}
}

// rssCandidate is a rendered page plus the source folder it lives in.
type rssCandidate struct {
	meta   *model.PageMeta
	folder string
}
