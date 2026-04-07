package app

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

var (
	md        goldmark.Markdown
	mentionRe = regexp.MustCompile(`(^|[^a-zA-Z0-9._/])@([a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)`)
)

func init() {
	md = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"),
			),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
		),
	)
}

func RenderMarkdown(source string) (string, error) {
	var buf bytes.Buffer
	if err := md.Convert([]byte(source), &buf); err != nil {
		return "", err
	}
	return linkMentions(buf.String()), nil
}

// linkMentions converts @username to profile links in rendered HTML,
// skipping code blocks, pre-formatted text, and existing links.
func linkMentions(html string) string {
	var result strings.Builder
	result.Grow(len(html))
	skipDepth := 0
	i := 0

	for i < len(html) {
		if html[i] == '<' {
			tagEnd := strings.IndexByte(html[i:], '>')
			if tagEnd == -1 {
				result.WriteString(html[i:])
				break
			}
			tag := html[i : i+tagEnd+1]
			result.WriteString(tag)

			tagLower := strings.ToLower(tag)
			if strings.HasPrefix(tagLower, "<code") || strings.HasPrefix(tagLower, "<pre") || strings.HasPrefix(tagLower, "<a ") || strings.HasPrefix(tagLower, "<a>") {
				skipDepth++
			} else if strings.HasPrefix(tagLower, "</code") || strings.HasPrefix(tagLower, "</pre") || strings.HasPrefix(tagLower, "</a") {
				if skipDepth > 0 {
					skipDepth--
				}
			}
			i += tagEnd + 1
		} else {
			nextTag := strings.IndexByte(html[i:], '<')
			if nextTag == -1 {
				nextTag = len(html) - i
			}
			text := html[i : i+nextTag]

			if skipDepth == 0 {
				text = mentionRe.ReplaceAllString(text, `${1}<a href="/user/${2}" class="mention">@${2}</a>`)
			}

			result.WriteString(text)
			i += nextTag
		}
	}

	return result.String()
}
