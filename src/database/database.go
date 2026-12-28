package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/VOVOplay/creatorcoaster.com/src/config"
	lg "github.com/VOVOplay/creatorcoaster.com/src/logging"
	"github.com/VOVOplay/creatorcoaster.com/src/myTypes"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

// Initializes the database and opens a connection for the lifetime of the program.
// database.Close() must be called when the process ends.
func Init(config config.Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s",
		config.DatabaseConfig.User,
		config.DatabaseConfig.Password,
		config.DatabaseConfig.Address,
		config.DatabaseConfig.Name,
	)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return err
	}

	err = db.Ping()
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return nil
}

// Closes the database connection
func Close() {
	if db != nil {
		db.Close()
	}
}

func isOffline() bool {
	if db == nil {
		return true
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if db.PingContext(ctx) == nil {
		return false
	} else {
		return true
	}
}

// Gets the staff member list from the table 'staff_list'
// If the staff_list is empty, it returns []myTypes.StaffMember{}, this behavior has to be handled in the callsite.
func GetStaffMemberList() ([]myTypes.StaffMember, error) {
	if isOffline() {
		return []myTypes.StaffMember{}, myTypes.ErrDatabseOffline
	}

	var staffList []myTypes.StaffMember

	rawStaffList, err := db.Query("SELECT * FROM staff_list")
	if err != nil {
		return []myTypes.StaffMember{}, myTypes.ErrUnknownDatabaseError
	}
	defer rawStaffList.Close()

	for rawStaffList.Next() {
		var staffMember myTypes.StaffMember
		err := rawStaffList.Scan(&staffMember.UserID, &staffMember.Username, &staffMember.ProfilePictureLink, &staffMember.Position, &staffMember.PositionPrettyName)
		if err != nil {
			return []myTypes.StaffMember{}, myTypes.ErrUnknownDatabaseError
		}
		staffList = append(staffList, staffMember)
	}

	if rawStaffList.Err() != nil {
		return []myTypes.StaffMember{}, myTypes.ErrUnknownDatabaseError
	}

	return staffList, nil
}

// Gets all of the blogs.
// The HTML field is missing in all of the articles.
func GetAllBlogs() ([]myTypes.Article, error) {
	if isOffline() {
		return []myTypes.Article{}, myTypes.ErrDatabseOffline
	}

	var allBlogs []myTypes.Article

	rawBlogs, err := db.Query("SELECT name, pretty_name, date, author, author_pfp_link, read_time FROM blog_posts")
	if err != nil {
		return []myTypes.Article{}, err
	}
	defer rawBlogs.Close()

	for rawBlogs.Next() {
		var blog myTypes.Article
		err := rawBlogs.Scan(&blog.Name, &blog.PrettyName, &blog.Info.Date, &blog.Info.Author, &blog.Info.AuthorPFPLink, &blog.Info.ReadTime)
		if err != nil {
			return []myTypes.Article{}, err
		}

		blog.Type = myTypes.BlogArticle
		allBlogs = append(allBlogs, blog)
	}

	if rawBlogs.Err() != nil {
		return []myTypes.Article{}, err
	}

	return allBlogs, nil
}

// Gets a blog by its name.
// renderer is the method that will render the HTML, aka. markdown.GenerateHTMLFromString()
func GetBlogByName(name string, renderer func(string) string) (myTypes.Article, error) {
	if isOffline() {
		return myTypes.Article{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT name, pretty_name, md_source, date, author, author_pfp_link, read_time FROM blog_posts WHERE name = ?"

	var blog myTypes.Article

	err := db.QueryRow(query, name).Scan(&blog.Name, &blog.PrettyName, &blog.MarkdownSource, &blog.Info.Date, &blog.Info.Author, &blog.Info.AuthorPFPLink, &blog.Info.ReadTime)
	if err != nil {
		return myTypes.Article{}, err
	}

	HTML := renderer(blog.MarkdownSource)
	blog.HTML = HTML

	blog.Type = myTypes.BlogArticle

	return blog, nil
}

func GetLatestBlog(renderer func(string) string) (myTypes.Article, error) {
	if isOffline() {
		return myTypes.Article{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT name, pretty_name, md_source, date, author, author_pfp_link, read_time FROM blog_posts ORDER BY date DESC LIMIT 0, 1"

	var blog myTypes.Article

	err := db.QueryRow(query).Scan(&blog.Name, &blog.PrettyName, &blog.MarkdownSource, &blog.Info.Date, &blog.Info.Author, &blog.Info.AuthorPFPLink, &blog.Info.ReadTime)
	if err != nil {
		fmt.Println(err)
		return myTypes.Article{}, err
	}

	HTML := renderer(blog.MarkdownSource)
	blog.HTML = HTML

	blog.Type = myTypes.BlogArticle

	return blog, nil
}

// Gets all of the wiki articles.
// The HTML field is missing in all of the articles.
func GetAllWikiArticles(firstArticleName string) ([]myTypes.Article, error) {
	if isOffline() {
		return []myTypes.Article{}, myTypes.ErrDatabseOffline
	}

	var allWikiArticles []myTypes.Article

	rawWikiArticles, err := db.Query("SELECT name, pretty_name, parent_category_id, last_edited_at, sort_order FROM wiki_articles")
	if err != nil {
		return []myTypes.Article{}, myTypes.ErrUnknownDatabaseError
	}
	defer rawWikiArticles.Close()

	for rawWikiArticles.Next() {
		var wikiArticle myTypes.Article
		var parentCategoryId *int
		err := rawWikiArticles.Scan(&wikiArticle.Name, &wikiArticle.PrettyName, &parentCategoryId, &wikiArticle.Info.Date, &wikiArticle.SortOrder)
		if err != nil {
			return []myTypes.Article{}, err
		}

		if parentCategoryId == nil {
			wikiArticle.ParentCategoryId = myTypes.RootCategoryId
		} else {
			wikiArticle.ParentCategoryId = *parentCategoryId
		}

		wikiArticle.Type = myTypes.WikiArticle

		if wikiArticle.Name == firstArticleName {
			wikiArticle.Info.IsFirstWikiArticle = true
		}

		allWikiArticles = append(allWikiArticles, wikiArticle)
	}

	if rawWikiArticles.Err() != nil {
		return []myTypes.Article{}, myTypes.ErrUnknownDatabaseError
	}

	return allWikiArticles, nil
}

// Gets a wiki article by its name.
// renderer is the method that will render the HTML, aka. markdown.GenerateHTMLFromString()
func GetWikiArticleByName(name string, renderer func(string) string) (myTypes.Article, error) {
	if isOffline() {
		return myTypes.Article{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT name, pretty_name, md_source, parent_category_id, last_edited_at FROM wiki_articles WHERE name = ?"

	var wikiArticle myTypes.Article
	var parentCategoryId *int

	err := db.QueryRow(query, name).Scan(&wikiArticle.Name, &wikiArticle.PrettyName, &wikiArticle.MarkdownSource, &parentCategoryId, &wikiArticle.Info.Date)
	if err != nil {
		return myTypes.Article{}, err
	}

	if parentCategoryId == nil {
		wikiArticle.ParentCategoryId = myTypes.RootCategoryId
	} else {
		wikiArticle.ParentCategoryId = *parentCategoryId
	}

	HTML := renderer(wikiArticle.MarkdownSource)
	wikiArticle.HTML = HTML

	wikiArticle.Type = myTypes.WikiArticle
	return wikiArticle, nil
}

func GetRawWikiCategories() ([]myTypes.RawCategory, error) {
	if isOffline() {
		return []myTypes.RawCategory{}, myTypes.ErrDatabseOffline
	}

	var allCategories []myTypes.RawCategory

	query := "SELECT id, pretty_name, sort_order, parent_category_id FROM wiki_categories"
	rawCategories, err := db.Query(query)
	if err != nil {
		return []myTypes.RawCategory{}, err
	}
	defer rawCategories.Close()

	for rawCategories.Next() {
		var rawCategory myTypes.RawCategory
		var parentCategoryId *int
		err := rawCategories.Scan(&rawCategory.Id, &rawCategory.Name, &rawCategory.SortOrder, &parentCategoryId)
		if err != nil {
			return []myTypes.RawCategory{}, err
		}

		if parentCategoryId == nil {
			rawCategory.ParentCategoryId = myTypes.RootCategoryId
		} else {
			rawCategory.ParentCategoryId = *parentCategoryId
		}

		allCategories = append(allCategories, rawCategory)
	}

	if rawCategories.Err() != nil {
		return []myTypes.RawCategory{}, err
	}

	return allCategories, nil
}

func GetRawWikiCategoryById(id int) (myTypes.RawCategory, error) {
	if isOffline() {
		return myTypes.RawCategory{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT id, pretty_name, sort_order, parent_category_id FROM wiki_categories WHERE id = ?"

	var rawCategory myTypes.RawCategory
	var parentCategoryId *int

	err := db.QueryRow(query, id).Scan(&rawCategory.Id, &rawCategory.Name, &rawCategory.SortOrder, &parentCategoryId)
	if err != nil {
		return myTypes.RawCategory{}, err
	}

	if parentCategoryId == nil {
		rawCategory.ParentCategoryId = myTypes.RootCategoryId
	} else {
		rawCategory.ParentCategoryId = *parentCategoryId
	}

	return rawCategory, nil
}

func SaveRawWikiCategory(rawCategory myTypes.RawCategory) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	// this converts the root category id into `nil` so that it properly works in the database as having no parent category
	var parentCategoryId *int
	if rawCategory.ParentCategoryId != myTypes.RootCategoryId {
		parentCategoryId = &rawCategory.ParentCategoryId
	}

	query := "INSERT INTO wiki_categories (pretty_name, sort_order, parent_category_id) VALUES (?, ?, ?)"

	_, err := db.Exec(query, rawCategory.Name, rawCategory.SortOrder, parentCategoryId)
	if err != nil {
		return err
	}

	return nil
}

func UpdateRawWikiCategory(newRawCategory myTypes.RawCategory, id int) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	// this converts the root category id into `nil` so that it properly works in the database as having no parent category
	var parentCategoryId *int
	if newRawCategory.ParentCategoryId != myTypes.RootCategoryId {
		parentCategoryId = &newRawCategory.ParentCategoryId
	}

	query := "UPDATE wiki_categories SET pretty_name = ?, sort_order = ?, parent_category_id = ? WHERE id = ?"

	_, err := db.Exec(query, newRawCategory.Name, newRawCategory.SortOrder, parentCategoryId, id)
	if err != nil {
		return err
	}

	return nil
}

func DeleteRawWikiCategory(id int) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "DELETE FROM wiki_categories WHERE id = ?"
	_, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}

// Saves a wiki article to the database.
func SaveWikiArticle(wikiArticle myTypes.Article) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	// this converts the root category id into `nil` so that it properly works in the database as having no parent category
	var parentCategoryId *int
	if wikiArticle.ParentCategoryId != myTypes.RootCategoryId {
		parentCategoryId = &wikiArticle.ParentCategoryId
	}

	query := "INSERT INTO wiki_articles (name, pretty_name, md_source, parent_category_id, last_edited_at, sort_order) VALUES (?, ?, ?, ?, ?, ?)"
	_, err := db.Exec(query, wikiArticle.Name, wikiArticle.PrettyName, wikiArticle.MarkdownSource, parentCategoryId, wikiArticle.Info.Date, wikiArticle.SortOrder)
	if err != nil {
		return err
	}

	return nil
}

// Updates a wiki article in the database.
// The previousName value is the old name. Even if the name hasn't changed, this value has to be provided.
func UpdateWikiArticle(newWikiArticle myTypes.Article, previousName string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	// this converts the root category id into `nil` so that it properly works in the database as having no parent category
	var parentCategoryId *int
	if newWikiArticle.ParentCategoryId != myTypes.RootCategoryId {
		parentCategoryId = &newWikiArticle.ParentCategoryId
	}

	query := "UPDATE wiki_articles SET name = ?, pretty_name = ?, md_source = ?, parent_category_id = ?, last_edited_at = ?, sort_order = ? WHERE name = ?"
	_, err := db.Exec(query, newWikiArticle.Name, newWikiArticle.PrettyName, newWikiArticle.MarkdownSource, parentCategoryId, newWikiArticle.Info.Date, newWikiArticle.SortOrder, previousName)
	if err != nil {
		return err
	}

	return nil
}

// Deletes a wiki article from the database by name.
func DeleteWikiArticle(name string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "DELETE FROM wiki_articles WHERE name = ?"
	_, err := db.Exec(query, name)
	if err != nil {
		return err
	}

	return nil
}

// Saves a blog post to the database.
func SaveBlogPost(blog myTypes.Article) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "INSERT INTO blog_posts (name, pretty_name, md_source, date, author, author_pfp_link, read_time) VALUES (?, ?, ?, ?, ?, ?, ?)"
	_, err := db.Exec(query, blog.Name, blog.PrettyName, blog.MarkdownSource, blog.Info.Date, blog.Info.Author, blog.Info.AuthorPFPLink, blog.Info.ReadTime)
	if err != nil {
		return err
	}

	return nil
}

// Updates a blog post in the database.
// The previousName value is the old name. Even if the name hasn't changed, this value has to be provided.
func UpdateBlogPost(newBlogPost myTypes.Article, previousName string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "UPDATE blog_posts SET name = ?, pretty_name = ?, md_source = ?, author = ?, author_pfp_link = ?, read_time = ? WHERE name = ?"
	_, err := db.Exec(query, newBlogPost.Name, newBlogPost.PrettyName, newBlogPost.MarkdownSource, newBlogPost.Info.Author, newBlogPost.Info.AuthorPFPLink, newBlogPost.Info.ReadTime, previousName)
	if err != nil {
		return err
	}

	return nil
}

// Deletes a blog post in the database.
func DeleteBlogArticle(name string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "DELETE FROM blog_posts WHERE name = ?"
	_, err := db.Exec(query, name)
	if err != nil {
		return err
	}

	return nil
}

// --- Variables

func GetVariableByName(name string) (myTypes.Variable, error) {
	if isOffline() {
		return myTypes.Variable{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT variable_contents FROM markdown_variables WHERE variable_name = ?"

	var variable myTypes.Variable
	variable.VariableName = name
	err := db.QueryRow(query, name).Scan(&variable.VariableContents)
	if err != nil {
		return myTypes.Variable{}, err
	}

	return variable, nil
}

func GetAllStandardVariables() ([]myTypes.Variable, error) {
	if isOffline() {
		return []myTypes.Variable{}, myTypes.ErrDatabseOffline
	}

	var allVariables []myTypes.Variable

	query := "SELECT variable_name, variable_contents FROM markdown_variables"

	rawVariables, err := db.Query(query)
	if err != nil {
		return []myTypes.Variable{}, err
	}
	defer rawVariables.Close()

	for rawVariables.Next() {
		var variable myTypes.Variable
		err := rawVariables.Scan(&variable.VariableName, &variable.VariableContents)
		if err != nil {
			return []myTypes.Variable{}, err
		}

		allVariables = append(allVariables, variable)
	}

	if rawVariables.Err() != nil {
		return []myTypes.Variable{}, err
	}

	return allVariables, nil
}

// Returns a channel variable.
func GetChannelVariableByName(name string) (myTypes.ChannelVariable, error) {
	if isOffline() {
		return myTypes.ChannelVariable{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT channel_name, channel_id FROM markdown_channel_variables WHERE variable_name = ?"

	var channel myTypes.ChannelVariable
	channel.VariableName = name
	err := db.QueryRow(query, name).Scan(&channel.ChannelName, &channel.ID)
	if err != nil {
		return myTypes.ChannelVariable{}, err
	}

	return channel, nil
}

func GetAllChannelVariables() ([]myTypes.ChannelVariable, error) {
	if isOffline() {
		return []myTypes.ChannelVariable{}, myTypes.ErrDatabseOffline
	}

	var allChannelVariables []myTypes.ChannelVariable

	query := "SELECT variable_name, channel_name, channel_id FROM markdown_channel_variables"

	rawChannelVariables, err := db.Query(query)
	if err != nil {
		return []myTypes.ChannelVariable{}, err
	}
	defer rawChannelVariables.Close()

	for rawChannelVariables.Next() {
		var channelVariable myTypes.ChannelVariable
		err := rawChannelVariables.Scan(&channelVariable.VariableName, &channelVariable.ChannelName, &channelVariable.ID)
		if err != nil {
			return []myTypes.ChannelVariable{}, err
		}

		allChannelVariables = append(allChannelVariables, channelVariable)
	}

	if rawChannelVariables.Err() != nil {
		return []myTypes.ChannelVariable{}, err
	}

	return allChannelVariables, nil
}

// Returns a role-user variable.
func GetRoleUserVariableByName(name string) (myTypes.RoleUserVariable, error) {
	if isOffline() {
		return myTypes.RoleUserVariable{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT role_user_name, role_user_id, variable_type FROM markdown_role_user_variables WHERE variable_name = ?"

	var roleUserVariable myTypes.RoleUserVariable
	roleUserVariable.VariableName = name
	var variableType int
	err := db.QueryRow(query, name).Scan(&roleUserVariable.RoleUserName, &roleUserVariable.ID, &variableType)
	if err != nil {
		return myTypes.RoleUserVariable{}, myTypes.ErrVariableNotFound
	}

	switch variableType {
	case int(myTypes.Role):
		roleUserVariable.Type = myTypes.Role
	case int(myTypes.User):
		roleUserVariable.Type = myTypes.User
	default:
		lg.Warn("Got value other than 0/1 from database in table 'markdown_role_user_variables' for field `variable_type`")
		roleUserVariable.Type = myTypes.User
	}

	return roleUserVariable, nil
}

func GetAllRoleUserVariables() ([]myTypes.RoleUserVariable, error) {
	if isOffline() {
		return []myTypes.RoleUserVariable{}, myTypes.ErrDatabseOffline
	}

	var allRoleUserVariables []myTypes.RoleUserVariable

	query := "SELECT variable_name, role_user_name, role_user_id, variable_type FROM markdown_role_user_variables"

	rawRoleUserVariables, err := db.Query(query)
	if err != nil {
		return []myTypes.RoleUserVariable{}, err
	}
	defer rawRoleUserVariables.Close()

	for rawRoleUserVariables.Next() {
		var roleUserVariable myTypes.RoleUserVariable
		var variableType int
		err := rawRoleUserVariables.Scan(&roleUserVariable.VariableName, &roleUserVariable.RoleUserName, &roleUserVariable.ID, &variableType)
		if err != nil {
			return []myTypes.RoleUserVariable{}, err
		}

		switch variableType {
		case int(myTypes.Role):
			roleUserVariable.Type = myTypes.Role
		case int(myTypes.User):
			roleUserVariable.Type = myTypes.User
		default:
			lg.Warn("Got value other than 0/1 from database in table 'markdown_role_user_variables' for field `variable_type`")
			roleUserVariable.Type = myTypes.User
		}

		allRoleUserVariables = append(allRoleUserVariables, roleUserVariable)
	}

	if rawRoleUserVariables.Err() != nil {
		return []myTypes.RoleUserVariable{}, err
	}

	return allRoleUserVariables, nil
}

// A helper function that calls other database functions to get all variables of all types
func GetAllVariables() ([]myTypes.Variable, []myTypes.ChannelVariable, []myTypes.RoleUserVariable, []error) {
	var errors []error

	standardVariables, err := GetAllStandardVariables()
	if err != nil {
		errors = append(errors, err)
	}

	channelVariables, err := GetAllChannelVariables()
	if err != nil {
		errors = append(errors, err)
	}

	roleUserVariables, err := GetAllRoleUserVariables()
	if err != nil {
		errors = append(errors, err)
	}

	if len(errors) != 0 {
		return standardVariables, channelVariables, roleUserVariables, errors
	}

	return standardVariables, channelVariables, roleUserVariables, nil
}

func DeleteStandardVariable(name string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "DELETE FROM markdown_variables WHERE variable_name = ?"
	_, err := db.Exec(query, name)
	if err != nil {
		return err
	}

	return nil
}

func DeleteChannelVariable(name string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "DELETE FROM markdown_channel_variables WHERE variable_name = ?"
	_, err := db.Exec(query, name)
	if err != nil {
		return err
	}

	return nil
}

func DeleteRoleUserVariable(name string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "DELETE FROM markdown_role_user_variables WHERE variable_name = ?"
	_, err := db.Exec(query, name)
	if err != nil {
		return err
	}

	return nil
}

func SaveStandardVariable(variable myTypes.Variable) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "INSERT INTO markdown_variables (variable_name, variable_contents) VALUES (?, ?)"
	_, err := db.Exec(query, variable.VariableName, variable.VariableContents)
	if err != nil {
		return err
	}

	return nil
}

func SaveChannelVariable(channelVariable myTypes.ChannelVariable) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "INSERT INTO markdown_channel_variables (variable_name, channel_name, channel_id) VALUES (?, ?, ?)"
	_, err := db.Exec(query, channelVariable.VariableName, channelVariable.ChannelName, channelVariable.ID)
	if err != nil {
		return err
	}

	return nil
}

func SaveRoleUserVariable(roleUserVariable myTypes.RoleUserVariable) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "INSERT INTO markdown_role_user_variables (variable_name, role_user_name, role_user_id, variable_type) VALUES (?, ?, ?, ?)"
	_, err := db.Exec(query, roleUserVariable.VariableName, roleUserVariable.RoleUserName, roleUserVariable.ID, roleUserVariable.Type)
	if err != nil {
		return err
	}

	return nil
}

func UpdateStandardVariable(newVariable myTypes.Variable, previousName string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "UPDATE markdown_variables SET variable_name = ?, variable_contents = ? WHERE variable_name = ?"
	_, err := db.Exec(query, newVariable.VariableName, newVariable.VariableContents, previousName)
	if err != nil {
		return err
	}

	return nil
}

func UpdateChannelVariable(newChannelVariable myTypes.ChannelVariable, previousName string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "UPDATE markdown_channel_variables SET variable_name = ?, channel_name = ?, channel_id = ? WHERE variable_name = ?"
	_, err := db.Exec(query, newChannelVariable.VariableName, newChannelVariable.ChannelName, newChannelVariable.ID, previousName)
	if err != nil {
		return err
	}

	return nil
}

func UpdateRoleUserVariable(newRoleUserVariable myTypes.RoleUserVariable, previousName string) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "UPDATE markdown_role_user_variables SET variable_name = ?, role_user_name = ?, role_user_id = ?, variable_type = ? WHERE variable_name = ?"
	_, err := db.Exec(query, newRoleUserVariable.VariableName, newRoleUserVariable.RoleUserName, newRoleUserVariable.ID, newRoleUserVariable.Type, previousName)
	if err != nil {
		return err
	}

	return nil
}

// --- Article sections

func SaveArticleSection(section myTypes.ArticleSection) error {
	if isOffline() {
		return myTypes.ErrDatabseOffline
	}

	query := "INSERT INTO article_sections (section_name, section_contents, discord_compatible_contents, article_name) VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE section_contents = VALUES(section_contents), discord_compatible_contents = VALUES(discord_compatible_contents)"
	_, err := db.Exec(query, section.Name, section.Contents, section.DiscordCompatibleContents, section.Article.Name)
	if err != nil {
		return err
	}

	return nil
}

func GetArticleSection(article myTypes.Article, sectionName string) (myTypes.ArticleSection, error) {
	if isOffline() {
		return myTypes.ArticleSection{}, myTypes.ErrDatabseOffline
	}

	query := "SELECT section_contents FROM article_sections WHERE article_name = ? AND section_name = ?"

	var articleSection myTypes.ArticleSection
	err := db.QueryRow(query, article.Name, sectionName).Scan(&articleSection.Contents)
	if err != nil {
		return myTypes.ArticleSection{}, err
	}

	articleSection.Article = article
	articleSection.Name = sectionName

	return articleSection, nil
}
