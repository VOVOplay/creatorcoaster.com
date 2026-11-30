package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// The main configuration from enviromental variables.
// Also includes the database configuration.
type Config struct {
	Port           string // The port which the program should be served on
	IsProduction   bool   // Is this prod?
	DatabaseConfig DatabaseConfig
	LoggingConfig  LoggingConfig
	WikiConfig     WikiConfig
	MarkdownConfig MarkdownConfig
}

// The configuration used to connect to the database
type DatabaseConfig struct {
	User     string
	Address  string
	Name     string
	Password string
}

type LoggingConfig struct {
	DiscordLoggingWebhookURL string
	LogDirectory             string
}

type WikiConfig struct {
	FirstArticleName string
}

type MarkdownConfig struct {
	ChannelPartialURL string
}

// Gets all of the config from enviromental variables.
// This includes the database configuration as well.
func GetConfig() (Config, error) {
	err := godotenv.Load("./config/.env")
	if err != nil {
		return Config{}, err
	}

	isProductionInt, _ := strconv.Atoi(os.Getenv("IS_PRODUCTION"))

	var isProduction bool
	if isProductionInt == 0 {
		isProduction = false
	} else {
		isProduction = true
	}

	return Config{
		Port:         os.Getenv("INTERNAL_PORT"),
		IsProduction: isProduction,
		DatabaseConfig: DatabaseConfig{
			User:     os.Getenv("DB_USER"),
			Address:  os.Getenv("DB_ADDRESS"),
			Name:     os.Getenv("DB_NAME"),
			Password: os.Getenv("DB_PASSWORD"),
		},
		LoggingConfig: LoggingConfig{
			DiscordLoggingWebhookURL: os.Getenv("DISCORD_LOGGING_WEBHOOK_URL"),
			LogDirectory:             os.Getenv("LOG_DIRECTORY"),
		},
		WikiConfig: WikiConfig{
			FirstArticleName: os.Getenv("WIKI_FIRST_ARTICLE_NAME"),
		},
		MarkdownConfig: MarkdownConfig{
			ChannelPartialURL: os.Getenv("CHANNEL_PARTIAL_URL"),
		},
	}, nil
}
