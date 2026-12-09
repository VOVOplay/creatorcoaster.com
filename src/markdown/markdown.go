package markdown

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/VOVOplay/creatorcoaster.com/src/config"
	lg "github.com/VOVOplay/creatorcoaster.com/src/logging"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

type markdownData struct {
	policy         bluemonday.Policy
	markdownConfig config.MarkdownConfig
}

var mdData *markdownData

func Init(markdownConfig config.MarkdownConfig) {
	mdData = &markdownData{
		policy:         configurePolicy(),
		markdownConfig: markdownConfig,
	}
}

func configurePolicy() bluemonday.Policy {
	policy := *bluemonday.NewPolicy()

	policy.AllowElements(
		"p", "div", "span", "br", "hr",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"strong", "em", "b", "i", "u", "s", "del", "mark", "sub", "sup",
		"ul", "ol", "li", "blockquote", "code", "pre",
		"a", "img", "input",
	)

	policy.AllowStandardURLs()
	policy.AllowAttrs("href", "title", "target").OnElements("a")
	policy.AllowAttrs("src", "alt", "title").OnElements("img")
	policy.AllowAttrs("type", "src", "class").OnElements("input")
	policy.AllowAttrs("class").OnElements("div", "pre")

	policy.AllowStyling()

	return policy
}

// Generates HTML from a string source.
// This uses all of the custom styling.
func GenerateHTMLFromString(sourceString string) string {
	if mdData == nil {
		lg.Errorf("Markdown generator was not initialized")
		return `<p class="md-paragraph">Could not generate HTML.</p>`
	}

	strippedString := StripArticleSectionSyntaxFromArticle(sourceString)

	source := []byte(strippedString)

	md := goldmark.New(
		goldmark.WithExtensions(
			&VariableExtension{mdData.markdownConfig.ChannelPartialURL},
			&TinyTextExtension{},
		),

		goldmark.WithParserOptions(
			parser.WithASTTransformers(
				util.Prioritized(&SpacerTransformer{}, 10),
			),
		),

		goldmark.WithRendererOptions(
			html.WithHardWraps(),

			renderer.WithNodeRenderers(
				util.Prioritized(&CustomParagraphRenderer{}, 10),
				util.Prioritized(&CustomHeadingRenderer{}, 10),
				util.Prioritized(&CustomBlockQuoteRenderer{}, 10),
				util.Prioritized(&CustomLargeCodeBlockRenderer{}, 10),
				util.Prioritized(&CustomUnorderedListRenderer{}, 10),
				util.Prioritized(&CustomSmallCodeRenderer{}, 10),
				util.Prioritized(&CustomSpacerRenderer{}, 10),
				util.Prioritized(&CustomHorizontalRuleRenderer{}, 10),
			),
		),
	)

	var buf bytes.Buffer
	err := md.Convert(source, &buf)
	if err != nil {
		lg.Errorf("Could not generate HTML from markdown: %d", err)
		return `<p class="md-paragraph">Could not generate HTML.</p>`
	}

	policy := configurePolicy()
	html := policy.Sanitize(buf.String())

	return html
}

// Loads the contents of a static markdown file in /config/static-markdown-content
func LoadStaticMarkdownFile(fileName string) string {
	filePath := filepath.Join(fmt.Sprintf("%v%v", mdData.markdownConfig.StaticMDContentDirectory, fileName))
	data, err := os.ReadFile(filePath)
	if err != nil {
		lg.Warnf("Could not load static markdown file: %v", fileName)
		return "Could not load markdown file."
	}
	data_str := string(data)

	return data_str
}
