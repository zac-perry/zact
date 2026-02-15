package main

import (
	"log"
	"net/http"
)

/*
buildSite orchestrates the entire site generation process.
It loads configuration, copies static files, collects content
from markdown files, and generates all HTML pages.
*/
func buildSite() {
	// Load site configuration
	siteConfig, err := loadSiteConfig("./config/site.yaml")
	if err != nil {
		log.Fatalf("Error loading site config: %v", err)
	}

	copyStaticFiles()

	// Build posts
	posts := collectPosts()
	buildHomePage(posts, siteConfig)
	buildPostsIndexPage(posts)
	buildPostIndividualPages(posts)

	// Build simple pages
	buildAboutPage()
	buildChangelogPage()

	// Build projects
	projects := collectProjects()
	buildProjectsIndexPage(projects)
	buildIndividualProjectPages(projects)

	log.Println("Site build complete")
}

/*
serve starts a local HTTP server on port 8080 to preview the generated site.
The server serves static files from the public/ directory.
*/
func serve() {
	http.Handle("/", http.FileServer(http.Dir("./public/")))
	log.Println("Dev server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

/*
main is the entry point for the static site generator.
It clears and rebuilds the public directory structure,
generates all site content, and starts the dev server.
*/
func main() {
	clearPublicAndRebuild()
	buildSite()
	serve()
}
