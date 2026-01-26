package main

import (
	"bufio"
	"bytes"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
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
 * Copies all static files (CSS, images, etc.) to the public directory
 */
func copyStaticFiles() {
	err := filepath.Walk("./static/", func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip the static directory itself
		if path == "./static/" {
			return nil
		}

		// Create relative path
		relPath, err := filepath.Rel("./static/", path)
		if err != nil {
			return err
		}

		destPath := filepath.Join("./public/", relPath)

		if info.IsDir() {
			// Create directory in public
			return os.MkdirAll(destPath, 0755)
		}

		// Copy file
		sourceFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer sourceFile.Close()

		destFile, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer destFile.Close()

		_, err = io.Copy(destFile, sourceFile)
		if err != nil {
			return err
		}

		log.Printf("Copied static file: %s -> %s\n", path, destPath)
		return nil
	})

	if err != nil {
		log.Fatal("Error copying static files: ", err.Error())
	}
}

/**
 * Driver function for building everything
 */
func buildSite() {
	// order:
	/*
				1. Copy static files (CSS, images, etc.)
				2. Collect all post data in content/posts
				3. Build the Home page
				4. Build the Posts index page with links
		    5. Build the individual post pages
	*/
	copyStaticFiles()
	posts := collectPosts()
	buildHomePage()
	buildPostsIndexPage(posts)
	buildPostIndividualPages(posts)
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

		// Convert markdown content to HTML
		markdownContent := contentParts[2]
		var htmlBuffer bytes.Buffer
		if err := goldmark.Convert(markdownContent, &htmlBuffer); err != nil {
			log.Fatal(
				"An error occurred converting markdown to HTML: ",
				err.Error(),
			)
		}
		post.Content = template.HTML(htmlBuffer.String())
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
	tmpl, err := template.ParseFiles("templates/post.html")
	if err != nil {
		log.Fatal("Error parsing post template: ", err.Error())
	}

	for _, post := range posts {
		// Create directory for the post
		postDir := filepath.Join("public", "posts", post.Slug)
		err := os.MkdirAll(postDir, 0755)
		if err != nil {
			log.Fatal("Error creating post directory: ", err.Error())
		}

		// Create the index.html file for this post
		filePath := filepath.Join(postDir, "index.html")
		file, err := os.Create(filePath)
		if err != nil {
			log.Fatal("Error creating post file: ", err.Error())
		}

		// Execute the template with the post data
		err = tmpl.Execute(file, post)
		if err != nil {
			log.Fatal("Error executing post template: ", err.Error())
		}

		file.Close()
		log.Printf("Generated post: %s\n", filePath)
	}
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
