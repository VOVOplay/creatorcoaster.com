package main

import (
	"log"
	"net/http"
	"os"

	"github.com/VOVOplay/creatorcoaster.com/src/auth"
	"github.com/VOVOplay/creatorcoaster.com/src/config"
	"github.com/VOVOplay/creatorcoaster.com/src/database"
	"github.com/VOVOplay/creatorcoaster.com/src/handlers"
	lg "github.com/VOVOplay/creatorcoaster.com/src/logging"
	"github.com/VOVOplay/creatorcoaster.com/src/markdown"
)

func main() {
	config, err := config.GetConfig()
	if err != nil {
		log.Fatal("Could not load .env file.")
	}

	lg.SetupLogging(config.LoggingConfig, config.IsProduction)

	db_err := database.Init(config)
	if db_err != nil {
		lg.Warn("Could not connect to the database")
		database.Close()
	}
	defer database.Close()

	auth, err := auth.New(auth.BuildAuthConfigFromEnv(config.IsProduction))
	if err != nil {
		lg.Errorf("Failed to initialize auth: %v", err)
		database.Close()
		os.Exit(1)
	}

	markdown.Init(config.MarkdownConfig)

	router := configureRouter(config, auth)

	lg.Infof("Server starting on port %v", config.Port)
	err = http.ListenAndServe(config.Port, router)
	if err != nil {
		lg.Errorf("Server crashed: %v", err)
		database.Close()
		os.Exit(1)
	}
}

func configureRouter(config config.Config, auth *auth.Auth) *http.ServeMux {
	router := http.NewServeMux()

	// Static
	fileServer := http.FileServerFS(os.DirFS(config.StaticFilesDirectory))
	router.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	pageHandler := handlers.NewPageHandler()
	wikiHandler := handlers.NewWikiHandler(config.WikiConfig)
	blogHandler := handlers.NewBlogHandler()
	adminHandler := handlers.NewAdminHandler(config, auth)
	discordEmbedHandler := handlers.NewDiscordEmbedHandler(config.Domain)

	router.HandleFunc("GET /{$}", pageHandler.HandleHome)
	router.HandleFunc("GET /", pageHandler.HandleNotFound)
	router.HandleFunc("GET /about/", pageHandler.HandleAbout)
	router.HandleFunc("GET /about-this-website/", pageHandler.HandleAboutWebsite)
	router.HandleFunc("GET /privacy/", pageHandler.HandlePrivacy)
	router.HandleFunc("GET /resources/", pageHandler.HandleResources)

	router.HandleFunc("GET /wiki/", wikiHandler.HandleWiki)

	router.HandleFunc("GET /blog/", blogHandler.HandleBlogLandingPage)
	router.HandleFunc("GET /blog/{specificBlogPost}/", blogHandler.HandleSpecificBlog)

	router.HandleFunc("GET /admin/", adminHandler.HandleAdmin)
	router.HandleFunc("GET /admin/{specificPage}/", adminHandler.HandleSpecificAdminPages)

	router.HandleFunc("GET /auth/discord/login", auth.Login)
	router.HandleFunc("GET /auth/discord/callback", auth.Callback)
	router.HandleFunc("POST /auth/discord/logout", auth.Logout)

	router.HandleFunc("GET /api/admin/{specificCommand}", adminHandler.HandleAPI)
	router.HandleFunc("POST /api/admin/{specificCommand}/", adminHandler.HandleAPI)
	router.HandleFunc("DELETE /api/admin/{specificCommand}/", adminHandler.HandleAPI)

	router.HandleFunc("GET /api/embed/{page...}", discordEmbedHandler.HandleDiscordEmbed)

	return router
}
