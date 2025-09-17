package textutils

import (
	"regexp"
	"strings"
)

// Compiled regex patterns cached at package initialization for performance
var (
	scriptRe       = regexp.MustCompile(`(?i)<script[^>]*>[\s\S]*?</script>`)
	styleRe        = regexp.MustCompile(`(?i)<style[^>]*>[\s\S]*?</style>`)
	htmlBreakRe    = regexp.MustCompile(`(?i)<br\s*/?>|</p>`)
	htmlTagRe      = regexp.MustCompile(`<[^>]+>`)
	multiNewlineRe = regexp.MustCompile(`\n\s*\n\s*\n+`)
	whitespaceRe   = regexp.MustCompile(`[ \t]+`)
)

// CleanHTML cleans HTML content and converts it to plain text
func CleanHTML(html string) string {
	// Decode common HTML entities
	html = strings.ReplaceAll(html, "&amp;", "&")
	html = strings.ReplaceAll(html, "&lt;", "<")
	html = strings.ReplaceAll(html, "&gt;", ">")
	html = strings.ReplaceAll(html, "&quot;", "\"")
	html = strings.ReplaceAll(html, "&#34;", "\"")
	html = strings.ReplaceAll(html, "&#39;", "'")
	html = strings.ReplaceAll(html, "&#x27;", "'")
	html = strings.ReplaceAll(html, "&#x2F;", "/")

	// Remove script and style elements completely
	html = scriptRe.ReplaceAllString(html, "")
	html = styleRe.ReplaceAllString(html, "")

	// Replace <br> and <p> tags with newlines
	html = htmlBreakRe.ReplaceAllString(html, "\n")

	// Remove all other HTML tags
	text := htmlTagRe.ReplaceAllString(html, "")

	// Clean up excessive whitespace
	text = multiNewlineRe.ReplaceAllString(text, "\n\n")
	text = whitespaceRe.ReplaceAllString(text, " ")

	return strings.TrimSpace(text)
}