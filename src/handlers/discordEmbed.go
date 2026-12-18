package handlers

import (
	"encoding/json"
	"net/http"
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

func (h *DiscordEmbedHandler) HandleDiscordEmbed(w http.ResponseWriter, r *http.Request) {
	whosJason := newEmbed(
		newSection(
			newText("Hello"),
			newAccessory(newMedia("https://images.creatorcoaster.com/cc-animated-logo-circle.gif")),
		),
		newSeparator(separatorSpacingLarge),
		newActionRow(
			newButton("https://cc.vovoplay.dev/", "Website", emoji{Name: "🫃"}),
			newButton("https://cc.vovoplay.dev/wiki", "Wiki", emoji{Name: "hello", ID: "15185"}),
			newButton("https://cc.vovoplay.dev/blog", "Blog", emoji{Name: "oi", ID: "5151", Animated: true}),
		),
	)

	encodedJSON, err := json.Marshal(whosJason)
	if err != nil {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(encodedJSON)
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
