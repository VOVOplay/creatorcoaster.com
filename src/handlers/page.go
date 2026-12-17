package handlers

import (
	"fmt"
	"net/http"

	"github.com/VOVOplay/creatorcoaster.com/src/database"
	"github.com/VOVOplay/creatorcoaster.com/src/markdown"
	"github.com/VOVOplay/creatorcoaster.com/src/myTypes"
	"github.com/VOVOplay/creatorcoaster.com/src/utils"
	"github.com/VOVOplay/creatorcoaster.com/src/views"
)

type PageHandler struct {
}

func NewPageHandler() *PageHandler {
	return &PageHandler{}
}

func (h *PageHandler) HandleHome(w http.ResponseWriter, r *http.Request) {
	// for caching
	w.Header().Set("Cache-Control", "public, max-age=60")

	latestBlog, err := database.GetLatestBlog(markdown.GenerateHTMLFromString)

	databaseOkay := true
	if err != nil {
		fmt.Println(err)
		databaseOkay = false
	}

	component := views.Home(latestBlog, databaseOkay)
	component.Render(r.Context(), w)
}

func (handler *PageHandler) HandleNotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	views.NotFound().Render(r.Context(), w)
}

func (h *PageHandler) HandleAbout(w http.ResponseWriter, r *http.Request) {
	aboutUsText := markdown.GenerateHTMLFromString(markdown.LoadStaticMarkdownFile("about_us.md"))

	staffList, err := database.GetStaffMemberList()
	databaseOkay := true
	if err != nil {
		databaseOkay = false
	}

	for i := range staffList {
		newPFPLink := utils.ChangeDiscordPFPResolution(staffList[i].ProfilePictureLink, 256)
		newPFPLink = utils.VerifyDiscordProfilePicture(newPFPLink)
		staffList[i].ProfilePictureLink = newPFPLink
	}

	sortedStaffList := sortStaffList(staffList)

	// for caching
	w.Header().Set("Cache-Control", "public, max-age=60")

	component := views.AboutUs(aboutUsText, sortedStaffList, databaseOkay)
	component.Render(r.Context(), w)
}

func (h *PageHandler) HandleAboutWebsite(w http.ResponseWriter, r *http.Request) {
	text := markdown.GenerateHTMLFromString(markdown.LoadStaticMarkdownFile("about_website.md"))

	w.Header().Set("Cache-Control", "public, max-age=60")

	component := views.GenericTextPage(text, "About this website")
	component.Render(r.Context(), w)
}

func (h *PageHandler) HandlePrivacy(w http.ResponseWriter, r *http.Request) {
	text := markdown.GenerateHTMLFromString(markdown.LoadStaticMarkdownFile("privacy.md"))

	w.Header().Set("Cache-Control", "public, max-age=60")

	component := views.GenericTextPage(text, "Privacy Policy")
	component.Render(r.Context(), w)
}

func (h *PageHandler) HandleResources(w http.ResponseWriter, r *http.Request) {
	text := markdown.GenerateHTMLFromString(markdown.LoadStaticMarkdownFile("resources.md"))

	w.Header().Set("Cache-Control", "public, max-age=60")

	component := views.GenericTextPage(text, "Resources")
	component.Render(r.Context(), w)
}

func sortStaffList(staffList []myTypes.StaffMember) []myTypes.StaffMember {
	correctOrder := []string{
		"owner",
		"head_manager",
		"manager",
		"head_admin",
		"admin",
		"head_moderator",
		"moderator",
		"support",
	}

	var sortedStaffList []myTypes.StaffMember

	for _, position := range correctOrder {
		for _, staffMember := range staffList {
			if staffMember.Position == position {
				sortedStaffList = append(sortedStaffList, staffMember)
			}
		}
	}

	return sortedStaffList
}
