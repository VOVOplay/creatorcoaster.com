package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/VOVOplay/creatorcoaster.com/src/database"
	lg "github.com/VOVOplay/creatorcoaster.com/src/logging"
	"github.com/VOVOplay/creatorcoaster.com/src/markdown"
	"github.com/VOVOplay/creatorcoaster.com/src/myTypes"
)

const (
	componentTypeActionRow    = 1
	componentTypeButton       = 2
	componentTypeSection      = 9
	componentTypeText         = 10
	componentTypeAccessory    = 11
	componentTypeMediaGallery = 12
	componentTypeSeparator    = 14
	componentTypeContainer    = 17

	buttonStyleLink = 5 // only thing allowed
)

type separatorSpacing int

const (
	separatorSpacingSmall = 1
	separatorSpacingLarge = 2
)

type DiscordEmbedHandler struct {
	Domain      string
	AboutUsText string
}

func NewDiscordEmbedHandler(domain string) *DiscordEmbedHandler {
	aboutUsText := markdown.LoadStaticMarkdownFile("about_us.md")
	return &DiscordEmbedHandler{
		Domain:      domain,
		AboutUsText: aboutUsText,
	}
}

// parses the /api/embed url to the original one (so for example / or /wiki/article)
func getOriginalPageURL(r *http.Request) *url.URL {
	url := *r.URL

	url.Path = strings.TrimPrefix(r.URL.Path, "/api/embed")
	if url.Path == "" {
		url.Path = "/"
	}

	url.RawPath = ""

	return &url
}

func (h *DiscordEmbedHandler) HandleDiscordEmbed(w http.ResponseWriter, r *http.Request) {
	originalURL := getOriginalPageURL(r)

	URLParts := strings.Split(strings.Trim(originalURL.Path, "/"), "/")

	var embed topLevel

	switch URLParts[0] {
	case "wiki":
		embed = h.createWikiEmbed(URLParts)
	case "blog":
		embed = h.createBlogEmbed(URLParts)
	case "about":
		embed = h.createAboutEmbed()
	default:
		embed = h.createGenericEmbed()
	}

	jsonEmbed, err := json.Marshal(embed)
	if err != nil {
		lg.Errorf("Failed to marshal JSON for embed: %v", err)
		http.Error(w, "Failed to generate embed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonEmbed)
}

func (h *DiscordEmbedHandler) createGenericEmbed() topLevel {
	embed := newEmbed(
		newSection(
			newAccessory(newMedia("https://images.creatorcoaster.com/cc-animated-logo-circle.gif")),
			newText("# Creator Coaster\nThe largest growing network of creators on the internet! Get free assets, tutorials, feedback and more..."),
		),
		newActionRow(
			newButton(fmt.Sprintf("%v", h.Domain), "Website", emoji{}),
			newButton(fmt.Sprintf("%vwiki", h.Domain), "Wiki", emoji{}),
			newButton(fmt.Sprintf("%vblog", h.Domain), "Blog", emoji{}),
		),
		newText("-# Not in the server yet? [Join now](https://discord.gg/creatorcoaster)"),
	)
	return embed
}

func (h *DiscordEmbedHandler) createWikiEmbed(URLParts []string) topLevel {
	if len(URLParts) != 2 || len(URLParts) < 2 {
		return h.defaultWikiEmbed()
	}

	articleName := URLParts[1]
	article, err := database.GetWikiArticleByName(articleName, markdown.GenerateHTMLFromString)
	if err != nil {
		return h.defaultWikiEmbed()
	}

	articleStart := h.formatStartOfArticle(article)

	return newEmbed(
		newSection(
			newAccessory(newMedia(fmt.Sprintf("%vstatic/assets/wiki-icon.png", h.Domain))),
			newText(fmt.Sprintf("# %v\n%v", article.PrettyName, articleStart)),
		),
		newActionRow(
			newButton(fmt.Sprintf("%vwiki/%v", h.Domain, article.Name), "Read Article", emoji{}),
		),
	)
}

// Used when the wiki article doesn't exist or for the first article
func (h *DiscordEmbedHandler) defaultWikiEmbed() topLevel {
	return newEmbed(
		newSection(
			newAccessory(newMedia(fmt.Sprintf("%vstatic/assets/wiki-icon.png", h.Domain))),
			newText("# Wiki\nLearn everything about Applications, Help Channels, Tickets and everything surrounding Creator Coaster."),
		),
		newActionRow(
			newButton(fmt.Sprintf("%vwiki", h.Domain), "Wiki", emoji{}), // TODO: Add wiki emoji
		),
	)
}

func (h *DiscordEmbedHandler) createBlogEmbed(URLParts []string) topLevel {
	if len(URLParts) != 2 || len(URLParts) < 2 {
		return h.defaultBlogEmbed()
	}

	blogName := URLParts[1]
	blog, err := database.GetBlogByName(blogName, markdown.GenerateHTMLFromString)
	if err != nil {
		return h.defaultBlogEmbed()
	}

	blogStart := h.formatStartOfArticle(blog)

	return newEmbed(
		newSection(
			newAccessory(newMedia("https://images.creatorcoaster.com/cc-animated-logo-circle.gif")),
			newText(fmt.Sprintf("# %v\n%v", blog.PrettyName, blogStart)),
		),
		newActionRow(
			newButton(fmt.Sprintf("%vblog/%v", h.Domain, blog.Name), "Read Blog Post", emoji{}),
		),
	)
}

func (h *DiscordEmbedHandler) defaultBlogEmbed() topLevel {
	return newEmbed(
		newSection(
			newAccessory(newMedia("https://images.creatorcoaster.com/cc-animated-logo-circle.gif")),
			newText("# CC Blog\nRead about the latest news from the Creator Coaster staff team."),
		),
		newActionRow(
			newButton(fmt.Sprintf("%vblog", h.Domain), "Blog", emoji{}), // TODO: Add blog emoji
		),
	)
}

func (h *DiscordEmbedHandler) createAboutEmbed() topLevel {
	aboutUsText := markdown.GenerateDiscordMarkdownFromString(h.AboutUsText)

	embed := newEmbed(
		newSection(
			newAccessory(newMedia("https://images.creatorcoaster.com/cc-animated-logo-circle.gif")),
			newText(fmt.Sprintf("# About Creator Coaster\n%v", aboutUsText)),
		),
	)

	return embed
}

// --

func (h *DiscordEmbedHandler) formatStartOfArticle(article myTypes.Article) string {
	discordMarkdown := markdown.GenerateDiscordMarkdownFromString(article.MarkdownSource)

	const chars int = 200
	runes := []rune(discordMarkdown)

	if len(runes) <= chars {
		return discordMarkdown
	}

	return fmt.Sprintf("%v... [read more](%vwiki/%v)", strings.TrimSpace(string(runes[:chars])), h.Domain, article.Name)
}

// ---

type container struct {
	Type       int         `json:"type"`
	Components []component `json:"components"`
}

func newContainer(components ...component) container {
	return container{
		Type:       componentTypeContainer,
		Components: components,
	}
}

// --

type section struct {
	Type       int         `json:"type"`
	Components []component `json:"components"`
	Accessory  accessory   `json:"accessory"`
}

func newSection(accessory accessory, components ...component) section {
	return section{
		Type:       componentTypeSection,
		Components: components,
		Accessory:  accessory,
	}
}

// --

type text struct {
	Type    int    `json:"type"`
	Content string `json:"content"`
}

func newText(content string) text {
	return text{
		Type:    componentTypeText,
		Content: content,
	}
}

// --

type accessory struct {
	Type  int   `json:"type"`
	Media media `json:"media"`
}

func newAccessory(media media) accessory {
	return accessory{
		Type:  componentTypeAccessory,
		Media: media,
	}
}

type media struct {
	URL string `json:"url"`
}

func newMedia(URL string) media {
	return media{
		URL: URL,
	}
}

// --

type actionRow struct {
	Type       int         `json:"type"`
	Components []component `json:"components"`
}

func newActionRow(components ...component) actionRow {
	return actionRow{
		Type:       componentTypeActionRow,
		Components: components,
	}
}

// --

type button struct {
	Type  int    `json:"type"`
	Style int    `json:"style"`
	URL   string `json:"url"`
	Label string `json:"label"`
	Emoji emoji  `json:"emoji,omitzero"`
}

func newButton(URL string, label string, emoji emoji) button {
	return button{
		Type:  componentTypeButton,
		Style: buttonStyleLink,
		URL:   URL,
		Label: label,
		Emoji: emoji,
	}
}

// Unicode Emojis: Just "Name"
// Discord Emojis: "Name" and "ID"
// Animated Discord Emojis: "Name", "ID" and "Animated"
type emoji struct {
	ID       string `json:"id,omitzero"`
	Name     string `json:"name,omitzero"`
	Animated bool   `json:"animated,omitzero"`
}

// --

type separator struct {
	Type    int `json:"type"`
	Spacing int `json:"spacing"`
}

func newSeparator(spacing separatorSpacing) separator {
	return separator{
		Type:    componentTypeSeparator,
		Spacing: int(spacing),
	}
}

// ---

type topLevel struct {
	TopLevelContainer container `json:"component"`
}

type component interface {
	isComponent()
}

func newEmbed(components ...component) topLevel {
	return topLevel{
		TopLevelContainer: newContainer(components...),
	}
}

func (c container) isComponent() {}
func (c section) isComponent()   {}
func (c text) isComponent()      {}
func (c accessory) isComponent() {}
func (c actionRow) isComponent() {}
func (c button) isComponent()    {}
func (c separator) isComponent() {}
