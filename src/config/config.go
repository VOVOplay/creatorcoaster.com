package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// The main configuration from enviromental variables.
// Also includes the database configuration.
type Config struct {
	Port                 string // The port which the program should be served on
	Domain               string
	InviteCode           string // The invite code to the server (not the whole link)
	IsProduction         bool   // Is this prod?
	StaticFilesDirectory string
	DatabaseConfig       DatabaseConfig
	LoggingConfig        LoggingConfig
	WikiConfig           WikiConfig
	MarkdownConfig       MarkdownConfig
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
	ChannelPartialURL        string
	StaticMDContentDirectory string
}

// Gets all of the config from enviromental variables.
// This includes the database configuration as well.
func GetConfig() (Config, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return Config{}, err
	}

	isProductionInt, _ := strconv.Atoi(getEnvVar("IS_PRODUCTION"))

	var isProduction bool
	if isProductionInt == 0 {
		isProduction = false
	} else {
		isProduction = true
	}

	return Config{
		Port:                 getEnvVar("INTERNAL_PORT"),
		Domain:               getEnvVar("DOMAIN"),
		InviteCode:           getEnvVar("INVITE_CODE"),
		IsProduction:         isProduction,
		StaticFilesDirectory: getEnvVar("STATIC_FILES_DIRECTORY"),
		DatabaseConfig: DatabaseConfig{
			User:     getEnvVar("DB_USER"),
			Address:  getEnvVar("DB_ADDRESS"),
			Name:     getEnvVar("DB_NAME"),
			Password: getEnvVar("DB_PASSWORD"),
		},
		LoggingConfig: LoggingConfig{
			DiscordLoggingWebhookURL: getEnvVar("DISCORD_LOGGING_WEBHOOK_URL"),
			LogDirectory:             getEnvVar("LOG_DIRECTORY"),
		},
		WikiConfig: WikiConfig{
			FirstArticleName: getEnvVar("WIKI_FIRST_ARTICLE_NAME"),
		},
		MarkdownConfig: MarkdownConfig{
			ChannelPartialURL:        getEnvVar("CHANNEL_PARTIAL_URL"),
			StaticMDContentDirectory: getEnvVar("STATIC_MD_CONTENT_DIRECTORY"),
		},
	}, nil
}

func getEnvVar(name string) string {
	variable := os.Getenv(name)
	if variable == "" {
		log.Printf("The environmental variable '%v' is not present.", name)
	}
	return variable
}
