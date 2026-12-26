package imageproc

import (
	"context"
	"path/filepath"
	"strings"

	logs "hanamark/logger"

	"github.com/spf13/viper"
)

// ogMaxWidth is the widest variant picked for a social preview image. 1200px
// is the size Facebook, LinkedIn and X all handle well.
const ogMaxWidth = 1200

// ResolveOgImage turns the `ogImage` front matter value into the url path used
// for og:image and twitter:image.
//
//   - empty values, remote urls (https://...) and root-relative paths
//     (/static/x.png) are returned unchanged.
//   - a relative path, written the same way as a markdown image
//     (../../assets/images/x.png), is resolved from the markdown file, run
//     through the image pipeline and the largest png/jpg variant up to 1200px
//     wide is returned. Crawlers do not reliably read webp, so the original
//     raster format is preferred.
//   - if the image cannot be found or processed, the copied original is used
//     when it exists, else "" so the template falls back to site.image.
//     Either way a warning is logged.
func ResolveOgImage(ctx context.Context, mdSourcePath, value, mdAssetsDestPath string) string {
	value = strings.TrimSpace(value)
	if !IsLocalImagePath(value) {
		return value
	}
	l := logs.GetLoggerctx(ctx)
	warnf := func(format string, args ...any) {
		if l != nil {
			l.Sugar().Warnf(format, args...)
		}
	}

	cleanPath, _ := ParseDestination(value)
	absPath, ok := ResolveImageSource(mdSourcePath, cleanPath)
	if !ok {
		warnf("ogImage %q referenced from %s was not found, the site default image will be used", value, mdSourcePath)
		return ""
	}

	if Enabled() {
		result, err := ProcessImage(ctx, absPath, ogMaxWidth, 0, nil, mdAssetsDestPath)
		if err == nil {
			variants := result.Fallback
			if len(variants) == 0 {
				warnf("ogImage %s has no png/jpg variant (image.backupOriginalFormat is off), using webp which some social crawlers ignore", absPath)
				variants = result.WebP
			}
			if len(variants) > 0 {
				return variants[len(variants)-1].URL // widths are sorted, last is the largest
			}
		} else {
			warnf("ogImage %s could not be processed, using the original file: %v", absPath, err)
		}
	}

	if u := originalPublicURL(absPath, mdAssetsDestPath); u != "" {
		return u
	}
	warnf("ogImage %s is not under the assets folder so it is not published, the site default image will be used", absPath)
	return ""
}

// originalPublicURL is the url of the copy of a source asset that the build
// puts in the output (mdAssetsSourcePath is mirrored into mdAssetsDestPath).
func originalPublicURL(absPath, mdAssetsDestPath string) string {
	assetsSrc := filepath.Clean(viper.GetString("filepath.mdAssetsSourcePath"))
	rel, err := filepath.Rel(assetsSrc, absPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ""
	}
	destHtmlDir := filepath.Clean(viper.GetString("filepath.destHtmlDir"))
	pub, err := filepath.Rel(destHtmlDir, filepath.Join(mdAssetsDestPath, rel))
	if err != nil || strings.HasPrefix(pub, "..") {
		return ""
	}
	return "/" + filepath.ToSlash(pub)
}
