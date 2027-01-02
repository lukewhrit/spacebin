package util

import (
	"regexp"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	"github.com/microcosm-cc/bluemonday"
)

// isSafeURL allows the URLs gomarkdown's Safelink accepts (http, https, ftp,
// mailto and relative paths) plus same-document fragment links such as
// "#heading", which can never carry a scheme.
func isSafeURL(dest []byte) bool {
	return (len(dest) > 0 && dest[0] == '#') || parser.IsSafeURL(dest)
}

// readerPolicy sanitizes rendered markdown before it is served as trusted HTML.
// The UGC policy only allows http, https and mailto URLs (plus relative links),
// so javascript:, data:, vbscript: and similar destinations are removed.
var readerPolicy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AddTargetBlankToFullyQualifiedLinks(true)
	p.RequireNoReferrerOnLinks(true)
	// allow base64 raster data images (png, jpeg, gif, webp); svg is still rejected
	p.AllowDataURIImages()
	// keep fenced code block language hints used for syntax highlighting
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^language-[\w+#.-]+$`)).OnElements("code")
	return p
}()

func ParseMarkdown(md []byte) []byte {
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs | parser.NoEmptyLineBeforeBlock
	p := parser.NewWithExtensions(extensions)
	doc := p.Parse(md)

	// create HTML renderer with extensions. SkipHTML drops raw HTML and
	// Safelink drops links and images with untrusted schemes (javascript:,
	// data:, vbscript:, ...), since pastes are untrusted input.
	htmlFlags := html.CommonFlags | html.HrefTargetBlank | html.SkipHTML | html.Safelink
	opts := html.RendererOptions{Flags: htmlFlags}
	renderer := html.NewRenderer(opts)
	renderer.IsSafeURLOverride = isSafeURL

	return readerPolicy.SanitizeBytes(markdown.Render(doc, renderer))
}
