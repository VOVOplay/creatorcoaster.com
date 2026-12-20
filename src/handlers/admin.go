package handlers

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/VOVOplay/creatorcoaster.com/src/auth"
	"github.com/VOVOplay/creatorcoaster.com/src/config"
	"github.com/VOVOplay/creatorcoaster.com/src/database"
	lg "github.com/VOVOplay/creatorcoaster.com/src/logging"
	"github.com/VOVOplay/creatorcoaster.com/src/markdown"
	"github.com/VOVOplay/creatorcoaster.com/src/myTypes"
	"github.com/VOVOplay/creatorcoaster.com/src/views"
	"github.com/a-h/templ"
)

const adminUserID uint64 = 758322333437394944

type AdminHandler struct {
	config config.Config
	auth   *auth.Auth
}

func NewAdminHandler(config config.Config, auth *auth.Auth) *AdminHandler {
	return &AdminHandler{
		auth:   auth,
		config: config,
	}
}

func (h *AdminHandler) hasAccess(r *http.Request) bool {
	id, ok := h.auth.UserID(r)
	if !ok {
		return false
	}

	if id != adminUserID {
		return false
	}

	return true
}

func (h *AdminHandler) HandleAdmin(w http.ResponseWriter, r *http.Request) {
	if !h.hasAccess(r) {
		component := views.Admin(false)
		component.Render(r.Context(), w)
		return
	}

	component := views.Admin(true)
	component.Render(r.Context(), w)
}

func (h *AdminHandler) HandleSpecificAdminPages(w http.ResponseWriter, r *http.Request) {
	if !h.hasAccess(r) {
		http.Redirect(w, r, "/admin/", http.StatusTemporaryRedirect)
		return
	}

	var component templ.Component

	switch r.PathValue("specificPage") {
	case "upload-wiki":
		rawCategories, err := database.GetRawWikiCategories()
		if err != nil {
			component = views.NotFound(r.URL.Path)
		} else {
			component = views.EditSpecificWikiArticle(myTypes.Article{}, rawCategories, database.GetAllVariables, markdown.GenerateHTMLFromString)
		}
	case "update-wiki":
		requestedArticleName := r.URL.Query().Get("name")
		requestedArticle, err1 := database.GetWikiArticleByName(requestedArticleName, markdown.GenerateHTMLFromString)
		rawCategories, err2 := database.GetRawWikiCategories()
		if err1 != nil || err2 != nil {
			component = views.NotFound(r.URL.Path)
		} else {
			component = views.EditSpecificWikiArticle(requestedArticle, rawCategories, database.GetAllVariables, markdown.GenerateHTMLFromString)
		}

	case "manage-wiki":
		allWikiArticles, _ := database.GetAllWikiArticles(h.config.WikiConfig.FirstArticleName)
		component = views.ManageWikiView(allWikiArticles)
	case "manage-categories":
		rawCategories, _ := database.GetRawWikiCategories()
		allArticles, _ := database.GetAllWikiArticles(h.config.WikiConfig.FirstArticleName)
		categoryItems := createCategoryItems(rawCategories, allArticles)
		component = views.ManageWikiCategoriesView(categoryItems)
	case "upload-category":
		rawCategories, _ := database.GetRawWikiCategories()
		allArticles, _ := database.GetAllWikiArticles(h.config.WikiConfig.FirstArticleName)
		component = views.EditSpecificWikiCategory(myTypes.RawCategory{}, rawCategories, allArticles)
	case "update-category":
		requestedCategoryIdString := r.URL.Query().Get("id")
		requestedCategoryId, err1 := strconv.Atoi(requestedCategoryIdString)

		requestedCategory, err2 := database.GetRawWikiCategoryById(requestedCategoryId)

		rawCategories, err3 := database.GetRawWikiCategories()
		allArticles, err4 := database.GetAllWikiArticles(h.config.WikiConfig.FirstArticleName)

		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			component = views.NotFound(r.URL.Path)
		} else {
			component = views.EditSpecificWikiCategory(requestedCategory, rawCategories, allArticles)
		}
	case "confirm-category-deletion-page":
		requestedCategoryIdString := r.URL.Query().Get("id")
		requestedCategoryId, err := strconv.Atoi(requestedCategoryIdString)

		requestedCategoryName := r.URL.Query().Get("name")

		if err != nil || requestedCategoryIdString == "" || requestedCategoryName == "" {
			component = views.NotFound(r.URL.Path)
		} else {
			component = views.ConfirmSidebarCategoryDeletion(requestedCategoryId, requestedCategoryName)
		}
	// --
	case "upload-blog":
		allBlogs, _ := database.GetAllBlogs()
		component = views.EditSpecificBlog(myTypes.Article{}, allBlogs, database.GetAllVariables, markdown.GenerateHTMLFromString)
	case "update-blog":
		allBlogs, _ := database.GetAllBlogs()

		requestedBlogName := r.URL.Query().Get("name")
		requestedBlog, err := database.GetBlogByName(requestedBlogName, markdown.GenerateHTMLFromString)
		if err != nil {
			component = views.NotFound(r.URL.Path)
		} else {
			component = views.EditSpecificBlog(requestedBlog, allBlogs, database.GetAllVariables, markdown.GenerateHTMLFromString)
		}
	case "manage-blog":
		allBlogs, _ := database.GetAllBlogs()
		component = views.ManageBlogView(allBlogs)
	// --
	case "manage-variable":
		standardVariables, channelVariables, roleUserVariables, errs := database.GetAllVariables()
		component = views.ManageVariablesView(standardVariables, channelVariables, roleUserVariables, errs)
	default:
		http.Redirect(w, r, "/admin/", http.StatusSeeOther)
		return
	}

	component.Render(r.Context(), w)
}

func (h *AdminHandler) HandleAPI(w http.ResponseWriter, r *http.Request) {
	if !h.hasAccess(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	switch r.PathValue("specificCommand") {
	case "upload-wiki":
		h.handleWikiUpload(w, r)
	case "update-wiki":
		h.handleWikiUpdate(w, r)
	case "delete-wiki":
		h.handleWikiDeletion(w, r)
	case "preview-wiki":
		h.handleWikiPreview(w, r)
	case "preview-wiki-sidebar":
		h.handleSidebarPreview(w, r)
	case "preview-wiki-sidebar-for-category-upload":
		h.handleSidebarPreviewForCategoryPage(w, r)
	case "upload-wiki-category":
		h.handleWikiCategoryUpload(w, r)
	case "update-wiki-category":
		h.handleWikiCategoryUpdate(w, r)
	case "delete-wiki-category":
		h.handleWikiCategoryDeletion(w, r)
	// --
	case "upload-blog":
		h.handleBlogUpload(w, r)
	case "update-blog":
		h.handleBlogUpdate(w, r)
	case "delete-blog":
		h.handleBlogDeletion(w, r)
	case "preview-blog":
		h.handleBlogPreview(w, r)
	// --
	case "delete-variable":
		h.handleVariableDeletion(w, r)
	case "show-edit-variable-card":
		h.handleShowEditVariableCard(w, r)
	case "upload-variable":
		h.handleVariableUpload(w, r)
	case "update-variable":
		h.handleVariableUpdate(w, r)
	default:
		http.Error(w, "Unknown API path", http.StatusNotFound)
		return
	}
}

// ---

func (h *AdminHandler) helperAssembleWikiArticle(r *http.Request) (myTypes.Article, error) {
	err := r.ParseForm()
	if err != nil {
		return myTypes.Article{}, err
	}

	name := r.FormValue("name")
	prettyName := r.FormValue("pretty-name")
	parentCategoryIdString := r.FormValue("parent-category-id")
	parentCategoryId, err := strconv.Atoi(parentCategoryIdString)
	if err != nil {
		parentCategoryId = myTypes.RootCategoryId
	}

	markdownSource := r.FormValue("md-source")
	HTML := markdown.GenerateHTMLFromString(markdownSource)

	sortOrderString := r.FormValue("sort-order")
	sortOrder, err := strconv.Atoi(sortOrderString)
	if err != nil {
		sortOrder = 999
	}

	lastEditedAt := time.Now().Unix()

	wikiArticle := myTypes.Article{
		Name:             name,
		PrettyName:       prettyName,
		HTML:             HTML,
		MarkdownSource:   markdownSource,
		ParentCategoryId: parentCategoryId,
		SortOrder:        sortOrder,
		Type:             myTypes.WikiArticle,
		Info: myTypes.ArticleInfo{
			Date: lastEditedAt,
		},
	}

	return wikiArticle, nil
}

func (h *AdminHandler) handleWikiUpload(w http.ResponseWriter, r *http.Request) {
	wikiArticle, err := h.helperAssembleWikiArticle(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	err = database.SaveWikiArticle(wikiArticle)
	if err != nil {
		fmt.Fprintf(w, "Database error: %v", err)
		return
	}

	_, err = markdown.ProcessAndSaveArticleSections(wikiArticle)
	if err != nil {
		fmt.Fprintf(w, "Error saving the article section: %v", err)
		return
	}

	fmt.Fprintf(w, "Successfully saved wiki article '%v'", wikiArticle.Name)
}

func (h *AdminHandler) handleWikiUpdate(w http.ResponseWriter, r *http.Request) {
	newWikiArticle, err := h.helperAssembleWikiArticle(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	previousName := r.FormValue("previous-name")

	err = database.UpdateWikiArticle(newWikiArticle, previousName)
	if err != nil {
		fmt.Fprintf(w, "Database error: %v", err)
		return
	}

	_, err = markdown.ProcessAndSaveArticleSections(newWikiArticle)
	if err != nil {
		fmt.Fprintf(w, "Error saving the article section: %v", err)
		return
	}

	fmt.Fprintf(w, "Successfully updated wiki article '%v'", newWikiArticle.Name)
}

func (h *AdminHandler) handleWikiDeletion(w http.ResponseWriter, r *http.Request) {
	articleName := r.URL.Query().Get("name")

	confirmed := r.URL.Query().Get("confirmed")
	if confirmed == "yes" {
		err := database.DeleteWikiArticle(articleName)
		if err != nil {
			fmt.Fprintf(w, "Could not delete article: '%v'", err)
			return
		}

		fmt.Fprintf(w, "") // This replaces the admin card, that's why it's nothing.
	} else {
		// Confirmation prompt
		deletionURL := fmt.Sprintf("/api/admin/delete-wiki?name=%v&confirmed=yes", articleName)
		fmt.Fprintf(w, `Are you sure? <a href="/admin/manage-wiki">No</a> | <a hx-delete="%v" hx-target="#admin-article-card-%v" hx-swap="outerHTML">Yes</a>`, deletionURL, articleName)
	}

}

func (h *AdminHandler) handleWikiPreview(w http.ResponseWriter, r *http.Request) {
	wikiArticle, err := h.helperAssembleWikiArticle(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	}

	component := views.GenericArticle(wikiArticle)
	component.Render(r.Context(), w)
}

func (h *AdminHandler) handleSidebarPreview(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form.", http.StatusBadRequest)
	}

	allArticles, err := database.GetAllWikiArticles(h.config.WikiConfig.FirstArticleName)
	if err != nil {
		http.Error(w, "Failed to get all articles for sidebar", http.StatusInternalServerError)
	}

	currentArticle, err := h.helperAssembleWikiArticle(r)
	if err != nil {
		http.Error(w, "Failed to generate current wiki article.", http.StatusBadRequest)
	}

	previousName := r.FormValue("previous-name")

	isAlreadyInDatabase := false
	if slices.ContainsFunc(allArticles, func(article myTypes.Article) bool {
		return article.Name == previousName
	}) {
		isAlreadyInDatabase = true
	}

	if isAlreadyInDatabase {
		for i, article := range allArticles { // find the old one and replace it with the current one
			if article.Name == previousName {
				allArticles[i] = currentArticle
				break
			}
		}
	} else {
		allArticles = append(allArticles, currentArticle)
	}

	rawCategories, err := database.GetRawWikiCategories()
	if err != nil {
		http.Error(w, "Failed to get raw categories for sidebar", http.StatusInternalServerError)
	}

	categoryItems := createCategoryItems(rawCategories, allArticles)

	component := views.Sidebar(currentArticle, categoryItems, myTypes.SidebarRenderConfig{ShowDebugInfo: true, DisableArticleLinks: true})
	component.Render(r.Context(), w)
}

// ---

func (h *AdminHandler) helperFigureOutReadTime(markdownSource string) string {
	wordsList := strings.Split(markdownSource, " ")
	wordCount := len(wordsList)

	readTimeMinutes := wordCount / 200

	if readTimeMinutes < 1 {
		return "<1 min read"
	} else if readTimeMinutes == 1 {
		return "1 min read"
	} else {
		return fmt.Sprintf("%v min read", readTimeMinutes)
	}
}

func (h *AdminHandler) helperAssembleBlogPost(r *http.Request) (myTypes.Article, error) {
	err := r.ParseForm()
	if err != nil {
		return myTypes.Article{}, err
	}

	name := r.FormValue("name")
	prettyName := r.FormValue("pretty-name")
	author := r.FormValue("author")
	authorPFPLink := r.FormValue("author-pfp-link")

	markdownSource := r.FormValue("md-source")
	HTML := markdown.GenerateHTMLFromString(markdownSource)

	date := time.Now().Unix()

	readTime := h.helperFigureOutReadTime(markdownSource)

	blog := myTypes.Article{
		Name:           name,
		PrettyName:     prettyName,
		MarkdownSource: markdownSource,
		HTML:           HTML,
		Type:           myTypes.BlogArticle,
		Info: myTypes.ArticleInfo{
			Author:        author,
			AuthorPFPLink: authorPFPLink,
			Date:          date,
			ReadTime:      readTime,
		},
	}
	return blog, nil
}

func (h *AdminHandler) handleBlogUpload(w http.ResponseWriter, r *http.Request) {
	blog, err := h.helperAssembleBlogPost(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	}

	err = database.SaveBlogPost(blog)
	if err != nil {
		fmt.Fprintf(w, "Database error: %v", err)
		return
	}

	fmt.Fprintf(w, "Successfully saved blog post '%v'", blog.Name)
}

func (h *AdminHandler) handleBlogPreview(w http.ResponseWriter, r *http.Request) {
	blogArticle, err := h.helperAssembleBlogPost(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	}

	component := views.GenericArticle(blogArticle)
	component.Render(r.Context(), w)
}

func (h *AdminHandler) handleBlogUpdate(w http.ResponseWriter, r *http.Request) {
	blog, err := h.helperAssembleBlogPost(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	}

	previousName := r.FormValue("previous-name")

	err = database.UpdateBlogPost(blog, previousName)
	if err != nil {
		fmt.Fprintf(w, "Database error: %v", err)
		return
	}

	fmt.Fprintf(w, "Successfully saved blog post '%v'", blog.Name)
}

func (h *AdminHandler) handleBlogDeletion(w http.ResponseWriter, r *http.Request) {
	blogName := r.URL.Query().Get("name")

	confirmed := r.URL.Query().Get("confirmed")
	if confirmed == "yes" {
		err := database.DeleteBlogArticle(blogName)
		if err != nil {
			fmt.Fprintf(w, "Could not delete article: '%v'", err)
			return
		}

		fmt.Fprintf(w, "") // This replaces the admin card, that's why it's nothing.
	} else {
		// Confirmation prompt
		deletionURL := fmt.Sprintf("/api/admin/delete-blog?name=%v&confirmed=yes", blogName)
		fmt.Fprintf(w, `Are you sure? <a href="/admin/manage-blog">No</a> | <a hx-delete="%v" hx-target="#admin-article-card-%v" hx-swap="outerHTML">Yes</a>`, deletionURL, blogName)
	}

}

// ---

func (h *AdminHandler) helperAssembleStandardVariable(r *http.Request) (myTypes.Variable, error) {
	err := r.ParseForm()
	if err != nil {
		return myTypes.Variable{}, err
	}

	variableName := r.FormValue("variable-name")
	variableContents := r.FormValue("contents")

	return myTypes.Variable{
		VariableName:     variableName,
		VariableContents: variableContents,
	}, nil
}

func (h *AdminHandler) helperAssembleChannelVariable(r *http.Request) (myTypes.ChannelVariable, error) {
	err := r.ParseForm()
	if err != nil {
		return myTypes.ChannelVariable{}, err
	}

	variableName := r.FormValue("variable-name")
	channelName := r.FormValue("channel-name")

	channelIDString := r.FormValue("channel-id")
	channelID, err := strconv.ParseUint(channelIDString, 10, 64)
	if err != nil {
		return myTypes.ChannelVariable{}, err
	}

	return myTypes.ChannelVariable{
		VariableName: variableName,
		ID:           channelID,
		ChannelName:  channelName,
	}, nil
}

func (h *AdminHandler) helperAssembleRoleUserVariable(r *http.Request) (myTypes.RoleUserVariable, error) {
	err := r.ParseForm()
	if err != nil {
		return myTypes.RoleUserVariable{}, err
	}

	variableName := r.FormValue("variable-name")
	roleUserName := r.FormValue("role-user-name")

	roleUserIDString := r.FormValue("role-user-id")
	roleUserID, err := strconv.ParseUint(roleUserIDString, 10, 64)
	if err != nil {
		return myTypes.RoleUserVariable{}, err
	}

	roleUserTypeString := r.FormValue("type")
	roleUserTypeInt, err := strconv.Atoi(roleUserTypeString)
	if err != nil {
		return myTypes.RoleUserVariable{}, err
	}
	var roleUserType myTypes.RoleUserType
	switch roleUserTypeInt {
	case int(myTypes.Role):
		roleUserType = myTypes.Role
	case int(myTypes.User):
		roleUserType = myTypes.User
	default:
		return myTypes.RoleUserVariable{}, fmt.Errorf("The role/user type is not correct.")
	}

	return myTypes.RoleUserVariable{
		VariableName: variableName,
		ID:           roleUserID,
		RoleUserName: roleUserName,
		Type:         roleUserType,
	}, nil

}

func (h *AdminHandler) handleVariableDeletion(w http.ResponseWriter, r *http.Request) {
	variableTypeString := r.URL.Query().Get("type") // should be myTypes.VariableKind
	variableType, err := strconv.Atoi(variableTypeString)
	if err != nil {
		http.Error(w, "The 'type' parameter in the API url is set incorrectly. It must be a valid myTypes.VariableKind", http.StatusBadRequest)
		return
	}

	variableName := r.URL.Query().Get("name")

	confirmed := r.URL.Query().Get("confirmed")
	if confirmed == "yes" {
		var deletionFunction func(string) error
		switch variableType {
		case int(myTypes.KindStandardVariable):
			deletionFunction = database.DeleteStandardVariable
		case int(myTypes.KindChannelVariable):
			deletionFunction = database.DeleteChannelVariable
		case int(myTypes.KindRoleUserVariable):
			deletionFunction = database.DeleteRoleUserVariable
		default:
			http.Error(w, "The 'type' parameter in the API url is set incorrectly. It must be a valid myTypes.VariableKind", http.StatusBadRequest)
		}

		err := deletionFunction(variableName)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to delete variable '%v': %v", variableName, err), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "")

	} else {
		var hxTargetURL string
		switch variableType {
		case int(myTypes.KindStandardVariable):
			hxTargetURL = fmt.Sprintf("#admin-variable-card-%v", variableName)
		case int(myTypes.KindChannelVariable):
			hxTargetURL = fmt.Sprintf("#admin-channel-variable-card-%v", variableName)
		case int(myTypes.KindRoleUserVariable):
			hxTargetURL = fmt.Sprintf("#admin-role-user-variable-card-%v", variableName)
		default:
			http.Error(w, "The 'type' parameter in the API url is set incorrectly. It must be a valid myTypes.VariableKind", http.StatusBadRequest)
		}
		deletionURL := fmt.Sprintf("/api/admin/delete-variable?name=%v&type=%v&confirmed=yes", variableName, variableType)
		fmt.Fprintf(w, `Are you sure? <a href="/admin/manage-variable">No</a> | <a hx-delete="%v" hx-target="%v" hx-swap="outerHTML">Yes</a>`, deletionURL, hxTargetURL)
	}
}

func (h *AdminHandler) handleVariableUpload(w http.ResponseWriter, r *http.Request) {
	variableTypeString := r.URL.Query().Get("type")
	variableType, err := strconv.Atoi(variableTypeString)
	if err != nil {
		http.Error(w, "The 'type' parameter in the API url is set incorrectly. It must be a valid myTypes.VariableKind", http.StatusBadRequest)
		return
	}

	switch variableType {
	case int(myTypes.KindStandardVariable):
		variable, err := h.helperAssembleStandardVariable(r)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		err = database.SaveStandardVariable(variable)
		if err != nil {
			fmt.Fprintf(w, "Database error: %v", err)
			return
		}

		component := views.StandardVariableCard(variable)
		component.Render(r.Context(), w)

	case int(myTypes.KindChannelVariable):
		channelVariable, err := h.helperAssembleChannelVariable(r)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		err = database.SaveChannelVariable(channelVariable)
		if err != nil {
			fmt.Fprintf(w, "Database error: %v", err)
			return
		}

		component := views.ChannelVariableCard(channelVariable)
		component.Render(r.Context(), w)

	case int(myTypes.KindRoleUserVariable):
		roleUserVariable, err := h.helperAssembleRoleUserVariable(r)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		err = database.SaveRoleUserVariable(roleUserVariable)
		if err != nil {
			fmt.Fprintf(w, "Database error: %v", err)
			return
		}

		component := views.RoleUserVariableCard(roleUserVariable)
		component.Render(r.Context(), w)
	}
}

func (h *AdminHandler) handleVariableUpdate(w http.ResponseWriter, r *http.Request) {
	variableTypeString := r.URL.Query().Get("type")
	variableType, err := strconv.Atoi(variableTypeString)
	if err != nil {
		http.Error(w, "The 'type' parameter in the API url is set incorrectly. It must be a valid myTypes.VariableKind", http.StatusBadRequest)
		return
	}

	switch variableType {
	case int(myTypes.KindStandardVariable):
		variable, err := h.helperAssembleStandardVariable(r)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		previousName := r.FormValue("previous-name")

		err = database.UpdateStandardVariable(variable, previousName)
		if err != nil {
			fmt.Fprintf(w, "Database error: %v", err)
			return
		}

		component := views.StandardVariableCard(variable)
		component.Render(r.Context(), w)

	case int(myTypes.KindChannelVariable):
		channelVariable, err := h.helperAssembleChannelVariable(r)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		previousName := r.FormValue("previous-name")

		err = database.UpdateChannelVariable(channelVariable, previousName)
		if err != nil {
			fmt.Fprintf(w, "Database error: %v", err)
			return
		}

		component := views.ChannelVariableCard(channelVariable)
		component.Render(r.Context(), w)

	case int(myTypes.KindRoleUserVariable):
		roleUserVariable, err := h.helperAssembleRoleUserVariable(r)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		previousName := r.FormValue("previous-name")

		err = database.UpdateRoleUserVariable(roleUserVariable, previousName)
		if err != nil {
			fmt.Fprintf(w, "Database error: %v", err)
			return
		}

		component := views.RoleUserVariableCard(roleUserVariable)
		component.Render(r.Context(), w)
	}
}

func (h *AdminHandler) handleShowEditVariableCard(w http.ResponseWriter, r *http.Request) {
	variableTypeString := r.URL.Query().Get("type")
	variableType, err := strconv.Atoi(variableTypeString)
	if err != nil {
		http.Error(w, "The 'type' parameter in the API url is set incorrectly. It must be a valid myTypes.VariableKind", http.StatusBadRequest)
		return
	}

	variableName := r.URL.Query().Get("name")

	// creating a new one (the name parameter isnt present)
	if variableName == "" {
		var component templ.Component
		switch variableType {
		case int(myTypes.KindStandardVariable):
			component = views.EditStandardVariableCard(myTypes.Variable{})
		case int(myTypes.KindChannelVariable):
			component = views.EditChannelVariableCard(myTypes.ChannelVariable{})
		case int(myTypes.KindRoleUserVariable):
			component = views.EditRoleUserVariableCard(myTypes.RoleUserVariable{})
		}
		component.Render(r.Context(), w)
		return
	}

	var component templ.Component
	switch variableType {
	case int(myTypes.KindStandardVariable):
		variable, err := database.GetVariableByName(variableName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		component = views.EditStandardVariableCard(variable)
	case int(myTypes.KindChannelVariable):
		channelVariable, err := database.GetChannelVariableByName(variableName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		component = views.EditChannelVariableCard(channelVariable)
	case int(myTypes.KindRoleUserVariable):
		roleUserVariable, err := database.GetRoleUserVariableByName(variableName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		component = views.EditRoleUserVariableCard(roleUserVariable)
	}

	component.Render(r.Context(), w)
}

func helperAssembleRawCategory(r *http.Request) myTypes.RawCategory {
	name := r.FormValue("name")
	parentCategoryIdString := r.FormValue("parent-category-id")
	parentCategoryId, err := strconv.Atoi(parentCategoryIdString)
	if err != nil {
		parentCategoryId = myTypes.RootCategoryId
	}

	sortOrderString := r.FormValue("sort-order")
	sortOrder, err := strconv.Atoi(sortOrderString)
	if err != nil {
		sortOrder = 999
	}

	idString := r.FormValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		lg.Errorf("Id not found for category %v when assembling it from its form", name)
		id = 0
	}

	return myTypes.RawCategory{
		Id:               id,
		Name:             name,
		ParentCategoryId: parentCategoryId,
		SortOrder:        sortOrder,
	}
}

func (h *AdminHandler) handleSidebarPreviewForCategoryPage(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form.", http.StatusBadRequest)
	}

	allArticles, err := database.GetAllWikiArticles(h.config.WikiConfig.FirstArticleName)
	if err != nil {
		http.Error(w, "Failed to get all articles for sidebar", http.StatusInternalServerError)
	}
	rawCategories, err := database.GetRawWikiCategories()
	if err != nil {
		http.Error(w, "Failed to get raw categories for sidebar", http.StatusInternalServerError)
	}

	currentRawCategory := helperAssembleRawCategory(r)

	previousName := r.FormValue("previous-name")

	isAlreadyInDatabase := false
	if slices.ContainsFunc(rawCategories, func(rawCategory myTypes.RawCategory) bool {
		return rawCategory.Name == previousName
	}) {
		isAlreadyInDatabase = true
	}

	if isAlreadyInDatabase {
		for i, rawCategory := range rawCategories { // find the old one and replace it with the current one
			if rawCategory.Name == previousName {
				currentRawCategory.Id = rawCategory.Id
				rawCategories[i] = currentRawCategory
				break
			}
		}
	} else {
		rawCategories = append(rawCategories, currentRawCategory)
	}

	categoryItems := createCategoryItems(rawCategories, allArticles)

	component := views.Sidebar(myTypes.Article{}, categoryItems, myTypes.SidebarRenderConfig{ShowDebugInfo: true, DisableArticleLinks: true})
	component.Render(r.Context(), w)
}

func (h *AdminHandler) handleWikiCategoryUpload(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form.", http.StatusBadRequest)
	}

	rawCategory := helperAssembleRawCategory(r)

	err = database.SaveRawWikiCategory(rawCategory)
	if err != nil {
		fmt.Fprintf(w, "Error saving the raw category to the database %v", err)
	}

	fmt.Fprintf(w, "Successfully saved wiki category '%v'", rawCategory.Name)
}

func (h *AdminHandler) handleWikiCategoryUpdate(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form.", http.StatusBadRequest)
	}

	rawCategory := helperAssembleRawCategory(r)

	err = database.UpdateRawWikiCategory(rawCategory, rawCategory.Id)
	if err != nil {
		fmt.Fprintf(w, "Error updating the raw category: %v", err)
	}

	fmt.Fprintf(w, "Successfully updated wiki category '%v'", rawCategory.Name)
}

func (h *AdminHandler) handleWikiCategoryDeletion(w http.ResponseWriter, r *http.Request) {
	idString := r.FormValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w, "The ID field in the url is incorrect.", http.StatusBadRequest)
		return
	}

	confirmed := r.URL.Query().Get("confirmed")
	if confirmed == "yes" {
		err := database.DeleteRawWikiCategory(id)
		if err != nil {
			fmt.Fprintf(w, "Could not delete category: '%v'", err)
			return
		}

		fmt.Fprintf(w, `Deleted, <a href="/admin/manage-categories">Go back</a>`)
	} else {
		// Confirmation prompt
		deletionURL := fmt.Sprintf("/api/admin/delete-wiki-category?id=%v&confirmed=yes", id)
		fmt.Fprintf(w, `Are you sure? <a href="/admin/manage-categories/">No</a> | <a hx-delete="%v" hx-target="#%v" hx-swap="outerHTML">Yes</a>`, deletionURL, id)
	}
}
