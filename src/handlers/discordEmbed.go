package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	lg "github.com/VOVOplay/creatorcoaster.com/src/logging"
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
}

func NewDiscordEmbedHandler() *DiscordEmbedHandler {
	return &DiscordEmbedHandler{}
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

	switch URLParts[0] {
	case "wiki":
		h.WikiEmbed(w, r, URLParts)
	case "blog":
		h.BlogEmbed(w, r, URLParts)
	case "about":
		h.AboutEmbed(w, r)
	default:
		h.GenericEmbed(w, r)
	}
}

func (h *DiscordEmbedHandler) GenericEmbed(w http.ResponseWriter, r *http.Request) {
	jason := newEmbed(
		newText("This is temporary - Generic"),
	)

	encodedJason, err := json.Marshal(jason)
	if err != nil {
		lg.Errorf("Failed to marshal JSON for generic embed: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(encodedJason)
}

func (h *DiscordEmbedHandler) WikiEmbed(w http.ResponseWriter, r *http.Request, URLParts []string) {
	jason := newEmbed(
		newText("This is temporary - Wiki"),
	)

	encodedJason, err := json.Marshal(jason)
	if err != nil {
		lg.Errorf("Failed to marshal JSON for wiki embed: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(encodedJason)
}

func (h *DiscordEmbedHandler) BlogEmbed(w http.ResponseWriter, r *http.Request, URLParts []string) {
	jason := newEmbed(
		newText("This is temporary - Blog"),
	)

	encodedJason, err := json.Marshal(jason)
	if err != nil {
		lg.Errorf("Failed to marshal JSON for blog embed: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(encodedJason)
}

func (h *DiscordEmbedHandler) AboutEmbed(w http.ResponseWriter, r *http.Request) {
	jason := newEmbed(
		newText("This is temporary - About Us"),
	)

	encodedJason, err := json.Marshal(jason)
	if err != nil {
		lg.Errorf("Failed to marshal JSON for about us embed: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(encodedJason)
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
}

func newSection(components ...component) section {
	return section{
		Type:       componentTypeSection,
		Components: components,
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

// TODO: add emoji support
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
