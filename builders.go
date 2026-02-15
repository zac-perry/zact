package main

import (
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
	}{
		Intro:       config.Intro,
		LatestPosts: latestPosts,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing home template: %v", err)
	}
	log.Println("Generated home page")
}

/*
buildPostsIndexPage generates the posts listing page (public/posts/index.html).
Displays all posts sorted by date (newest first) in an ls-style format.
*/
func buildPostsIndexPage(posts []Post) {
	tmpl, err := template.ParseFiles("templates/posts.html")
	if err != nil {
		log.Fatalf("Error parsing posts template: %v", err)
	}

	file, err := os.Create("public/posts/index.html")
	if err != nil {
		log.Fatalf("Error creating posts index: %v", err)
	}
	defer file.Close()

	// Sort posts by date (newest first)
	sortedPosts := make([]Post, len(posts))
	copy(sortedPosts, posts)
	sort.Slice(sortedPosts, func(i, j int) bool {
		return sortedPosts[i].Date > sortedPosts[j].Date
	})

	data := struct {
		Title string
		Posts []Post
	}{
		Title: "Posts",
		Posts: sortedPosts,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing posts template: %v", err)
	}
	log.Println("Generated posts index page")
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
		if err := buildIndividualPage(tmpl, "public/posts", post.Slug, post); err != nil {
			log.Fatalf("Error building post %s: %v", post.Slug, err)
		}
		log.Printf("Generated post: %s", post.Slug)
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
	}{
		Title:    "Projects",
		Projects: sortedProjects,
	}

	if err := tmpl.Execute(file, data); err != nil {
		log.Fatalf("Error executing projects template: %v", err)
	}
	log.Println("Generated projects index page")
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
		if err := buildIndividualPage(tmpl, "public/projects", project.Slug, project); err != nil {
			log.Fatalf("Error building project %s: %v", project.Slug, err)
		}
		log.Printf("Generated project: %s", project.Slug)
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

	if err := tmpl.Execute(file, page); err != nil {
		log.Fatalf("Error executing %s template: %v", title, err)
	}
	log.Printf("Generated %s page", title)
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
