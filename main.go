package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

// siteConfig is global so all builder functions can access socials, intro text, etc.
var siteConfig SiteConfig

/*
buildSite runs the full site generation pipeline: load config, copy static files,
collect markdown content, and generate all the HTML pages.
*/
func buildSite() {
	// Load site configuration
	var err error
	siteConfig, err = loadSiteConfig("./config/site.yaml")
	if err != nil {
		log.Fatalf("Error loading site config: %v", err)
	}

	copyStaticFiles()

	// Collect content
	posts := collectPosts()
	projects := collectProjects()

	// Build pages
	logger := NewLogger("pages")
	logger.Start()

	buildHomePage(posts, siteConfig)
	logger.Item("home")

	buildPostsIndexPage(posts)
	logger.Item("posts index")

	buildPostIndividualPages(posts)
	LogInfo(fmt.Sprintf("  + %d posts", len(posts)))

	buildAboutPage()
	logger.Item("about")

	buildArchivePage(posts)
	logger.Item("archive")

	buildChangelogPage()
	logger.Item("changelog")

	build404Page()
	logger.Item("404")

	buildProjectsIndexPage(projects)
	logger.Item("projects index")

	buildIndividualProjectPages(projects)
	LogInfo(fmt.Sprintf("  + %d projects", len(projects)))

	buildTagPages(posts, projects)
	LogInfo("  + tag pages")

	buildRobotsTxt()
	logger.Item("robots.txt")

	logger.Done()

	fmt.Println("\n✓ Build complete")
}

/*
serve spins up a local dev server on :8080. Handles custom 404 pages
since Go's default FileServer doesn't do that for us.
*/
func serve() {
	fs := http.Dir("./public/")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		f, err := fs.Open(path)
		if err != nil {
			// No file extension and no trailing slash? Try adding /index.html
			// This handles clean URLs like /posts/my-post -> /posts/my-post/index.html
			if !strings.HasSuffix(path, "/") && !strings.Contains(path[strings.LastIndex(path, "/")+1:], ".") {
				f, err = fs.Open(path + "/index.html")
			}
		}

		if err != nil {
			// Serve our custom 404 page instead of the boring default
			w.WriteHeader(http.StatusNotFound)
			content, err := os.ReadFile("./public/404.html")
			if err != nil {
				http.Error(w, "404 Not Found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(content)
			return
		}
		f.Close()

		http.FileServer(fs).ServeHTTP(w, r)
	})

	fmt.Println("\n━━━ Server ━━━")
	fmt.Println("Running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

/*
main wipes the public folder and rebuilds everything. Pass "build" as the
first arg to just build and exit (used by CI); otherwise it also starts
the local dev server.
*/
func main() {
	clearPublicAndRebuild()
	buildSite()

	if len(os.Args) > 1 && os.Args[1] == "build" {
		return
	}

	serve()
}
