package main

import (
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"sort"
)

/*
buildHomePage generates the site's home page (public/index.html).
It displays the intro text from config and the 5 most recent posts
sorted by date (newest first).
*/
func buildHomePage(posts []Post, config SiteConfig) {
	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		log.Fatalf("Error parsing home template: %v", err)
	}

	file, err := os.Create("public/index.html")
	if err != nil {
		log.Fatalf("Error creating home page: %v", err)
	}
	defer file.Close()

	// Sort posts by date (newest first) and take top 5
	sortedPosts := make([]Post, len(posts))
	copy(sortedPosts, posts)
	sort.Slice(sortedPosts, func(i, j int) bool {
		return sortedPosts[i].Date > sortedPosts[j].Date
	})

	latestPosts := sortedPosts
	if len(sortedPosts) > 5 {
		latestPosts = sortedPosts[:5]
	}

	data := struct {
		Intro       string
		LatestPosts []Post
		Socials     []SocialLink
	}{
		Intro:       config.Intro,
		LatestPosts: latestPosts,
		Socials:     config.Socials,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing home template: %v", err)
	}
}

/*
buildPostsIndexPage generates paginated posts listing pages.
Creates public/posts/index.html for page 1, and public/posts/page/N/index.html
for subsequent pages. Each page shows up to 15 posts.
*/
func buildPostsIndexPage(posts []Post) {
	const postsPerPage = 15

	tmpl, err := template.ParseFiles("templates/posts.html")
	if err != nil {
		log.Fatalf("Error parsing posts template: %v", err)
	}

	// Sort posts by date (newest first)
	sortedPosts := make([]Post, len(posts))
	copy(sortedPosts, posts)
	sort.Slice(sortedPosts, func(i, j int) bool {
		return sortedPosts[i].Date > sortedPosts[j].Date
	})

	// Calculate total pages
	totalPages := (len(sortedPosts) + postsPerPage - 1) / postsPerPage
	if totalPages == 0 {
		totalPages = 1
	}

	for page := 1; page <= totalPages; page++ {
		// Calculate slice bounds for this page
		start := (page - 1) * postsPerPage
		end := start + postsPerPage
		if end > len(sortedPosts) {
			end = len(sortedPosts)
		}

		pagePosts := sortedPosts[start:end]

		// Build pagination info
		pagination := Pagination{
			CurrentPage:      page,
			TotalPages:       totalPages,
			CurrentPageRoman: toRoman(page),
			TotalPagesRoman:  toRoman(totalPages),
			HasPrev:          page > 1,
			HasNext:          page < totalPages,
		}

		if pagination.HasPrev {
			if page == 2 {
				pagination.PrevURL = "/posts/"
			} else {
				pagination.PrevURL = fmt.Sprintf("/posts/page/%d/", page-1)
			}
		}
		if pagination.HasNext {
			pagination.NextURL = fmt.Sprintf("/posts/page/%d/", page+1)
		}

		data := struct {
			Title      string
			Posts      []Post
			Pagination Pagination
			Socials    []SocialLink
		}{
			Title:      "Posts",
			Posts:      pagePosts,
			Pagination: pagination,
			Socials:    siteConfig.Socials,
		}

		// Determine output path
		var outputPath string
		if page == 1 {
			outputPath = "public/posts/index.html"
		} else {
			dir := fmt.Sprintf("public/posts/page/%d", page)
			if err := os.MkdirAll(dir, 0755); err != nil {
				log.Fatalf("Error creating page directory: %v", err)
			}
			outputPath = filepath.Join(dir, "index.html")
		}

		file, err := os.Create(outputPath)
		if err != nil {
			log.Fatalf("Error creating posts page %d: %v", page, err)
		}

		if err := tmpl.Execute(file, data); err != nil {
			file.Close()
			log.Fatalf("Error executing posts template for page %d: %v", page, err)
		}
		file.Close()
	}
}

/*
buildPostIndividualPages generates individual HTML pages for each post.
Each post gets its own directory with an index.html file
(e.g., public/posts/my-post/index.html).
*/
func buildPostIndividualPages(posts []Post) {
	tmpl, err := template.ParseFiles("templates/post.html")
	if err != nil {
		log.Fatalf("Error parsing post template: %v", err)
	}

	for _, post := range posts {
		data := struct {
			Post
			Socials []SocialLink
		}{
			Post:    post,
			Socials: siteConfig.Socials,
		}
		if err := buildIndividualPage(tmpl, "public/posts", post.Slug, data); err != nil {
			log.Fatalf("Error building post %s: %v", post.Slug, err)
		}
	}
}

/*
buildProjectsIndexPage generates the projects listing page (public/projects/index.html).
Displays all projects sorted by date (newest first) in an ls-style format.
*/
func buildProjectsIndexPage(projects []Project) {
	tmpl, err := template.ParseFiles("templates/projects.html")
	if err != nil {
		log.Fatalf("Error parsing projects template: %v", err)
	}

	file, err := os.Create("public/projects/index.html")
	if err != nil {
		log.Fatalf("Error creating projects index: %v", err)
	}
	defer file.Close()

	// Sort projects by date (newest first)
	sortedProjects := make([]Project, len(projects))
	copy(sortedProjects, projects)
	sort.Slice(sortedProjects, func(i, j int) bool {
		return sortedProjects[i].Date > sortedProjects[j].Date
	})

	data := struct {
		Title    string
		Projects []Project
		Socials  []SocialLink
	}{
		Title:    "Projects",
		Projects: sortedProjects,
		Socials:  siteConfig.Socials,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing projects template: %v", err)
	}
}

/*
buildIndividualProjectPages generates individual HTML pages for each project.
Each project gets its own directory with an index.html file
(e.g., public/projects/my-project/index.html).
*/
func buildIndividualProjectPages(projects []Project) {
	tmpl, err := template.ParseFiles("templates/project.html")
	if err != nil {
		log.Fatalf("Error parsing project template: %v", err)
	}

	for _, project := range projects {
		data := struct {
			Project
			Socials []SocialLink
		}{
			Project: project,
			Socials: siteConfig.Socials,
		}
		if err := buildIndividualPage(tmpl, "public/projects", project.Slug, data); err != nil {
			log.Fatalf("Error building project %s: %v", project.Slug, err)
		}
	}
}

/*
buildIndividualPage is a helper that creates a directory and index.html
for a single content item (post or project). It handles directory creation
and template execution for any content type.
*/
func buildIndividualPage(tmpl *template.Template, baseDir, slug string, data any) error {
	dir := filepath.Join(baseDir, slug)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filePath := filepath.Join(dir, "index.html")
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	return tmpl.Execute(file, data)
}

/*
buildSimplePage is a helper for building single-page sections like
About and Changelog. It parses a markdown file (no frontmatter),
applies a template, and outputs to the specified path.
*/
func buildSimplePage(contentPath, templatePath, outputPath, title string) {
	page, err := parsePageData(contentPath, title)
	if err != nil {
		log.Fatalf("Error parsing %s content: %v", title, err)
	}

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Fatalf("Error parsing %s template: %v", title, err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		log.Fatalf("Error creating %s page: %v", title, err)
	}
	defer file.Close()

	data := struct {
		Page
		Socials []SocialLink
	}{
		Page:    page,
		Socials: siteConfig.Socials,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing %s template: %v", title, err)
	}
}

/*
buildAboutPage generates the about page (public/about/index.html)
from content/about.md using templates/about.html.
*/
func buildAboutPage() {
	buildSimplePage(
		"content/about.md",
		"templates/about.html",
		"public/about/index.html",
		"About",
	)
}

/*
buildChangelogPage generates the changelog page (public/changelog/index.html)
from content/changelog.md using templates/changelog.html.
*/
func buildChangelogPage() {
	buildSimplePage(
		"content/changelog.md",
		"templates/changelog.html",
		"public/changelog/index.html",
		"Changelog",
	)
}

/*
build404Page generates the 404 error page (public/404.html).
Features ASCII art and a friendly error message.
*/
func build404Page() {
	tmpl, err := template.ParseFiles("templates/404.html")
	if err != nil {
		log.Fatalf("Error parsing 404 template: %v", err)
	}

	file, err := os.Create("public/404.html")
	if err != nil {
		log.Fatalf("Error creating 404 page: %v", err)
	}
	defer file.Close()

	data := struct {
		Title   string
		Socials []SocialLink
	}{
		Title:   "404 - Not Found",
		Socials: siteConfig.Socials,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing 404 template: %v", err)
	}
}

/*
buildArchivePage generates the archive page (public/archive/index.html).
Groups all posts by year (newest first) for easy browsing of older content.
*/
func buildArchivePage(posts []Post) {
	tmpl, err := template.ParseFiles("templates/archive.html")
	if err != nil {
		log.Fatalf("Error parsing archive template: %v", err)
	}

	// Sort posts by date (newest first)
	sortedPosts := make([]Post, len(posts))
	copy(sortedPosts, posts)
	sort.Slice(sortedPosts, func(i, j int) bool {
		return sortedPosts[i].Date > sortedPosts[j].Date
	})

	// Group posts by year
	yearMap := make(map[string][]Post)
	var years []string

	for _, post := range sortedPosts {
		year := post.Date[:4] // Extract year from "YYYY-MM-DD"
		if _, exists := yearMap[year]; !exists {
			years = append(years, year)
		}
		yearMap[year] = append(yearMap[year], post)
	}

	// Sort years (newest first)
	sort.Sort(sort.Reverse(sort.StringSlice(years)))

	// Build year groups
	var yearGroups []YearGroup
	for _, year := range years {
		yearGroups = append(yearGroups, YearGroup{
			Year:  year,
			Posts: yearMap[year],
		})
	}

	file, err := os.Create("public/archive/index.html")
	if err != nil {
		log.Fatalf("Error creating archive page: %v", err)
	}
	defer file.Close()

	data := struct {
		Title      string
		YearGroups []YearGroup
		TotalPosts int
		Socials    []SocialLink
	}{
		Title:      "Archive",
		YearGroups: yearGroups,
		TotalPosts: len(posts),
		Socials:    siteConfig.Socials,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing archive template: %v", err)
	}
}

/*
TagInfo holds information about a tag for the tags index page.
*/
type TagInfo struct {
	Name  string
	Count int
}

/*
tagContent holds the posts and projects for a single tag.
*/
type tagContent struct {
	Posts    []Post
	Projects []Project
}

/*
buildTagPages generates individual pages for each unique tag,
plus an index page at /tags/ listing all tags.
Collects tags from both posts and projects.
*/
func buildTagPages(posts []Post, projects []Project) {
	tagTmpl, err := template.ParseFiles("templates/tag.html")
	if err != nil {
		log.Fatalf("Error parsing tag template: %v", err)
	}

	// Collect all unique tags and their content (posts and projects)
	tagMap := make(map[string]*tagContent)

	for _, post := range posts {
		for _, tag := range post.Tags {
			if tagMap[tag] == nil {
				tagMap[tag] = &tagContent{}
			}
			tagMap[tag].Posts = append(tagMap[tag].Posts, post)
		}
	}

	for _, project := range projects {
		for _, tag := range project.Tags {
			if tagMap[tag] == nil {
				tagMap[tag] = &tagContent{}
			}
			tagMap[tag].Projects = append(tagMap[tag].Projects, project)
		}
	}

	// Create tags directory
	if err := os.MkdirAll("public/tags", 0755); err != nil {
		log.Fatalf("Error creating tags directory: %v", err)
	}

	// Build tag info list for index page (count is posts + projects)
	var tagInfos []TagInfo
	for tag, content := range tagMap {
		tagInfos = append(tagInfos, TagInfo{
			Name:  tag,
			Count: len(content.Posts) + len(content.Projects),
		})
	}

	// Sort tags alphabetically
	sort.Slice(tagInfos, func(i, j int) bool {
		return tagInfos[i].Name < tagInfos[j].Name
	})

	// Generate tags index page
	indexTmpl, err := template.ParseFiles("templates/tags.html")
	if err != nil {
		log.Fatalf("Error parsing tags index template: %v", err)
	}

	indexFile, err := os.Create("public/tags/index.html")
	if err != nil {
		log.Fatalf("Error creating tags index: %v", err)
	}

	indexData := struct {
		Title    string
		Tags     []TagInfo
		TagCount int
		Socials  []SocialLink
	}{
		Title:    "Tags",
		Tags:     tagInfos,
		TagCount: len(tagInfos),
		Socials:  siteConfig.Socials,
	}

	if err := indexTmpl.Execute(indexFile, indexData); err != nil {
		indexFile.Close()
		log.Fatalf("Error executing tags index template: %v", err)
	}
	indexFile.Close()

	// Generate a page for each tag
	for tag, content := range tagMap {
		// Sort posts by date (newest first)
		sort.Slice(content.Posts, func(i, j int) bool {
			return content.Posts[i].Date > content.Posts[j].Date
		})

		// Sort projects by date (newest first)
		sort.Slice(content.Projects, func(i, j int) bool {
			return content.Projects[i].Date > content.Projects[j].Date
		})

		// Create tag directory
		tagDir := filepath.Join("public/tags", tag)
		if err := os.MkdirAll(tagDir, 0755); err != nil {
			log.Fatalf("Error creating tag directory %s: %v", tag, err)
		}

		file, err := os.Create(filepath.Join(tagDir, "index.html"))
		if err != nil {
			log.Fatalf("Error creating tag page %s: %v", tag, err)
		}

		data := struct {
			Tag          string
			Posts        []Post
			Projects     []Project
			PostCount    int
			ProjectCount int
			TotalCount   int
			Socials      []SocialLink
		}{
			Tag:          tag,
			Posts:        content.Posts,
			Projects:     content.Projects,
			PostCount:    len(content.Posts),
			ProjectCount: len(content.Projects),
			TotalCount:   len(content.Posts) + len(content.Projects),
			Socials:      siteConfig.Socials,
		}

		if err := tagTmpl.Execute(file, data); err != nil {
			file.Close()
			log.Fatalf("Error executing tag template for %s: %v", tag, err)
		}
		file.Close()
	}
}
