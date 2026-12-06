package database

import (
	"fmt"
	"os"
	"path/filepath"

	lg "github.com/VOVOplay/creatorcoaster.com/src/logging"
)

// Loads the contents of a static markdown file in /config/static-markdown-content
func LoadStaticMarkdownFile(fileName string) string {
	filePath := filepath.Join(fmt.Sprintf("./config/static-markdown-content/%v", fileName))
	data, err := os.ReadFile(filePath)
	if err != nil {
		lg.Warnf("Could not load static markdown file: %v", fileName)
		return "Could not load markdown file."
	}
	data_str := string(data)

	return data_str
}
