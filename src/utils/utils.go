package utils

import (
	"net/http"
	"net/url"
	"strconv"
)

// Changes the "size" parameter of a discord pfp url based on the given target resolution
// When it fails, it returns the original URL string
func ChangeDiscordPFPResolution(URLString string, targetResolution int) string {
	URL, err := url.Parse(URLString)
	if err != nil {
		return URLString
	}

	values := URL.Query()
	values.Set("size", strconv.Itoa(targetResolution))

	URL.RawQuery = values.Encode()

	return URL.String()
}

// Tries to fetch a discord profile picture. If it succeeds, it returns the same URL. If it doesn't succeed, it returns a url of a static generic not-found pfp
func VerifyDiscordProfilePicture(URL string) string {
	response, _ := http.Get(URL)
	if response.StatusCode >= 300 || response.StatusCode < 200 {
		return "/static/assets/unknown_profile_picture.png"
	}
	return URL
}
