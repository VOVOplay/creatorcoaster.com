package utils

import (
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
