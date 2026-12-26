package imageproc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// ogTestSite builds a tiny site layout and points viper and the working dir at it.
func ogTestSite(t *testing.T) (mdPath, assetsDest string) {
	t.Helper()
	tmp := t.TempDir()
	sourceMDDir := filepath.Join(tmp, "source_md")
	assetsSrc := filepath.Join(sourceMDDir, "assets")
	destHtmlDir := filepath.Join(tmp, "output_html")
	assetsDest = filepath.Join(destHtmlDir, "assets")

	writeTestPNG(t, filepath.Join(assetsSrc, "images", "wide.png"), 1600, 800)
	writeTestPNG(t, filepath.Join(assetsSrc, "images", "small.png"), 300, 200)
	writeTestPNG(t, filepath.Join(assetsSrc, "images", "Pasted image 1.png"), 400, 400)
	if err := os.WriteFile(filepath.Join(assetsSrc, "images", "broken.png"), []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	// the build copies assets into the output
	if err := os.MkdirAll(filepath.Join(assetsDest, "images"), 0o755); err != nil {
		t.Fatal(err)
	}

	viper.Reset()
	viper.Set("filepath.sourceMDDir", sourceMDDir)
	viper.Set("filepath.mdAssetsSourcePath", assetsSrc)
	viper.Set("filepath.destHtmlDir", destHtmlDir)
	t.Cleanup(viper.Reset)

	origWD, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWD) })

	return filepath.Join(sourceMDDir, "blogs", "2026_01", "post.md"), assetsDest
}

func TestResolveOgImagePassThrough(t *testing.T) {
	md, dest := ogTestSite(t)
	for _, v := range []string{"", "https://example.com/a.png", "/static/images/og.png"} {
		if got := ResolveOgImage(t.Context(), md, v, dest); got != v {
			t.Errorf("%q should pass through unchanged, got %q", v, got)
		}
	}
}

func TestResolveOgImageRelativePathUsesLargestRasterUpTo1200(t *testing.T) {
	md, dest := ogTestSite(t)

	got := ResolveOgImage(t.Context(), md, "../../assets/images/wide.png", dest)
	if got != "/assets/generated/assets/images/wide-1200w.png" {
		t.Errorf("wide image: got %q", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dest), strings.TrimPrefix(got, "/"))); err != nil {
		t.Errorf("variant was not published: %v", err)
	}

	got = ResolveOgImage(t.Context(), md, "../../assets/images/small.png", dest)
	if got != "/assets/generated/assets/images/small-300w.png" {
		t.Errorf("small image must not be upscaled: got %q", got)
	}

	got = ResolveOgImage(t.Context(), md, "../../assets/images/Pasted%20image%201.png", dest)
	if got != "/assets/generated/assets/images/Pasted image 1-400w.png" {
		t.Errorf("percent-encoded path: got %q", got)
	}
}

func TestResolveOgImageFallbacks(t *testing.T) {
	md, dest := ogTestSite(t)

	if got := ResolveOgImage(t.Context(), md, "../../assets/images/missing.png", dest); got != "" {
		t.Errorf("missing image should give empty (site default), got %q", got)
	}

	// cannot be decoded: the copied original is used
	if got := ResolveOgImage(t.Context(), md, "../../assets/images/broken.png", dest); got != "/assets/images/broken.png" {
		t.Errorf("undecodable image should fall back to the copied original, got %q", got)
	}

	// image processing turned off: the copied original is used
	viper.Set("image.enabled", false)
	if got := ResolveOgImage(t.Context(), md, "../../assets/images/wide.png", dest); got != "/assets/images/wide.png" {
		t.Errorf("image.enabled=false should use the original, got %q", got)
	}
}
