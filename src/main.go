package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/VOVOplay/creatorcoaster.com/src/auth"
	"github.com/VOVOplay/creatorcoaster.com/src/config"
	"github.com/VOVOplay/creatorcoaster.com/src/database"
	"github.com/VOVOplay/creatorcoaster.com/src/handlers"
)

func main() {
	config := config.GetConfig()
	db_err := database.Init(config)
	if db_err != nil {
		fmt.Println("Warning: Could not connect to database.")
		database.Close()
	}
	defer database.Close()

	auth, err := auth.New(auth.BuildAuthConfigFromEnv(config.IsProduction))
	if err != nil {
		log.Fatal(err)
	}

	router := configureRouter(auth)

	err = http.ListenAndServe(config.Port, router)
	if err != nil {
		log.Fatal("Server crashed: ", err)
	}
}

func configureRouter(auth *auth.Auth) *http.ServeMux {
	router := http.NewServeMux()

	// Static
	fileServer := http.FileServer(http.Dir("static"))
	router.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	pageHandler := handlers.NewPageHandler()
	wikiHandler := handlers.NewWikiHandler()
	blogHandler := handlers.NewBlogHandler()
	adminHandler := handlers.NewAdminHandler(auth)

	router.HandleFunc("GET /", pageHandler.HandleHome)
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

	return router
}
