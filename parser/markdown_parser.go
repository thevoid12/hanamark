package parser

import (
	"context"
	"fmt"
	"hanamark/imageproc"
	"hanamark/model"
	"hanamark/util"
	"os"
	"strings"

	"github.com/gomarkdown/markdown/ast"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	"github.com/spf13/viper"
)

// ParseMarkdownToHtml parses markdown from source directory into html string
func ParseMarkdownToHtml(ctx context.Context, sourceMDPath string) (string, error) {

	mdInputfile, err := os.ReadFile(sourceMDPath)
	if err != nil {
		return "", err
	}
	fm, err := ParseFrontMatter(ctx, sourceMDPath)
	if err != nil {
		return "", err
	}

	if len(fm) > 0 {
		// we got to strip it off from the markdown file
		mdInputfile = StripFrontMatter(ctx, mdInputfile)
	}
	// create markdown parser with extensions
	extensions := (parser.CommonExtensions &^ parser.MathJax) | parser.AutoHeadingIDs | parser.NoEmptyLineBeforeBlock | parser.SuperSubscript | parser.Includes | parser.OrderedListStart
	p := parser.NewWithExtensions(extensions)
	doc := p.Parse(mdInputfile)
	rewriteMdLinksToHtml(doc)
	// create HTML renderer with extensions
	htmlFlags := html.CommonFlags | html.HrefTargetBlank
	opts := html.RendererOptions{Flags: htmlFlags}
	if imageproc.Enabled() {
		wantsBanner := strings.EqualFold(fmt.Sprint(fm[string(model.FIRST_IMAGE_PRESET)]), imageproc.PresetBanner)
		opts.RenderNodeHook = imageproc.NewImageRenderHook(ctx, sourceMDPath, viper.GetString("filepath.mdAssetsDestPath"), wantsBanner)
	}
	renderer := html.NewRenderer(opts)
	result := markdown.Render(doc, renderer)

	return string(result), nil
}

// rewriteMdLinksToHtml walks the AST and rewrites relative links pointing to
// ".md" source files (eg. "./paper_reading/test.md") so they point to the
// generated ".html" output instead, since the output tree mirrors the
// source tree but with .md files rendered to .html.
func rewriteMdLinksToHtml(doc ast.Node) {
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if !entering {
			return ast.GoToNext
		}
		link, ok := node.(*ast.Link)
		if !ok {
			return ast.GoToNext
		}
		dest := string(link.Destination)
		if dest == "" {
			return ast.GoToNext
		}
		// leave external links, mailto, and anchors untouched
		if strings.Contains(dest, "://") || strings.HasPrefix(dest, "mailto:") {
			return ast.GoToNext
		}

		path := dest
		suffix := ""
		if idx := strings.IndexAny(path, "?#"); idx != -1 {
			suffix = path[idx:]
			path = path[:idx]
		}
		if strings.HasSuffix(path, ".md") {
			path = strings.TrimSuffix(path, ".md") + ".html"
			link.Destination = []byte(path + suffix)
		}
		return ast.GoToNext
	})
}

// TODO: need to take care of fontmatter as well
func ExtractHeadingInMarkdown(ctx context.Context, sourceMDPath string) (string, error) {
	// Read the Markdown file
	mdInputfile, err := os.ReadFile(sourceMDPath)
	if err != nil {
		return "", fmt.Errorf("error reading file: %w", err)
	}

	fm, err := ParseFrontMatter(ctx, sourceMDPath)
	if err != nil {
		return "", err
	}

	if len(fm) > 0 {
		// we got to strip it off from the markdown file
		mdInputfile = StripFrontMatter(ctx, mdInputfile)
	}

	// Configure parser extensions
	extensions := (parser.CommonExtensions &^ parser.MathJax) |
		parser.AutoHeadingIDs |
		parser.NoEmptyLineBeforeBlock |
		parser.SuperSubscript |
		parser.Includes

	// Create parser and parse document
	p := parser.NewWithExtensions(extensions)
	parentDoc := p.Parse(mdInputfile)
	firstChild := parentDoc.AsContainer().Children[0]
	heading := RecurseThroughAST(firstChild)
	heading = util.CleanSpaces(heading)

	return heading, nil
}

// RecurseThroughAST recurses through the abstract syntax tree to fetch the heading
func RecurseThroughAST(node ast.Node) string {
	if node == nil {
		return ""
	}

	// If it's a leaf node, extract and return its text
	leafNode := node.AsLeaf()
	if leafNode != nil {
		return string(leafNode.Literal)
	}

	// traversing all child nodes and accumulating text
	var result string
	for _, child := range node.GetChildren() {
		result += RecurseThroughAST(child) + " "
	}

	return result
}
