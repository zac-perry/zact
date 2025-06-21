package main

import (
	"bufio"
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

/**
	* Clears all public directories and rebuilds the structure
  * This is called in order to refresh all templates + generated html in the case of updates
*/
func clearPublicAndRebuild() {
	log.Printf("%s ...destroying public and all internal directories\n", string("\U0001F6A7"))
	err := os.RemoveAll("./public/")
	if err != nil {
		log.Fatal(
			"An error occured when removing and rebuilding the public directory: ",
			err.Error(),
		)
	}

	file, err := os.Open("./config/folder-config.txt")
	if err != nil {
		log.Fatal(
			"An error occured when removing and rebuilding the public directory: ",
			err.Error(),
		)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		log.Printf("%s ...rebuilding dir: %s\n", string("\U0001f528"), line)

		err = os.Mkdir(line, 0755)
		if err != nil {
			log.Fatal(
				"An error occured when removing and rebuilding the public directory: ",
				err.Error(),
			)
		}
	}

	log.Printf(
		"%s Success! The public directory folder structure has been rebuilt",
		string("\U0001f680"),
	)
}

/**
 * Driver function for building everything
 */
func buildSite() {
	// order:
	/*
				1. Collect all post data in content/posts
				2. Build the Home page
				3. Build the Posts index page with links
		    4. Build the individual post pages
	*/
	posts := collectPosts()
	buildHomePage()
	buildPostsIndexPage(posts)
	// buildPostsIndividualPages()
}

/****
	* Functions for parsing post data
****/
type Post struct {
	Title    string   `yaml:"title"`
	Date     string   `yaml:"date"`
	Tags     []string `yaml:"tags"`
	Slug     string
	Filepath string
	Content  template.HTML
}

func collectPosts() []Post {
	dir := "./content/posts/"
	posts := make([]Post, 0)

	filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if filepath.Ext(path) == ".md" {
			fmt.Println("Parsing: ", path)
			post := parsePostData(path)
			posts = append(posts, post)
		}

		return nil
	})

	return posts
}

func parsePostData(filePath string) Post {
	// Read all content in the file
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(
			"An error occured trying to parse a post file.",
			err.Error(),
		)
	}

	// parsing out the yaml header here. This is the general metadata for the post
	var post Post
	contentParts := bytes.Split(content, []byte("---"))
	if len(contentParts) == 3 {
		yaml.Unmarshal(contentParts[1], &post)
	}

	filename := filepath.Base(filePath)
	post.Slug = strings.TrimSuffix(filename, ".md")
	post.Filepath = filePath

	return post
}

/****
	* Functions to build out the different pages
****/
func buildHomePage() {
	tmpl, _ := template.ParseFiles("templates/home.html")
	file, _ := os.Create("public/index.html")
	defer file.Close()

	tmpl.Execute(file, "")
}

func buildPostsIndexPage(posts []Post) {
	tmpl, _ := template.ParseFiles("templates/posts.html")
	file, _ := os.Create("public/posts/index.html")
	defer file.Close()

	data := struct {
		Title string
		Posts []Post
	}{
		Title: "Epic posts",
		Posts: posts,
	}

	tmpl.Execute(file, data)
}

func buildPostIndividualPages(posts []Post) {
	// parse the md into html
	// insert it into the Post html template then
}

// Optional serve to test locally
func serve() {
	http.Handle("/", http.FileServer(http.Dir("./public/")))
	log.Println("Dev server running on :8080")
	http.ListenAndServe(":8080", nil)
}

func main() {
	clearPublicAndRebuild()
	buildSite()
	serve()
}
