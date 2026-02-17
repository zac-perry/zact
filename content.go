package main

import (
	"bytes"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"gopkg.in/yaml.v3"
)

// mdParser handles markdown->HTML with syntax highlighting and footnotes baked in
var mdParser = goldmark.New(
	goldmark.WithExtensions(
		highlighting.NewHighlighting(
			highlighting.WithStyle("monokai"),
			highlighting.WithFormatOptions(),
		),
		extension.Footnote,
	),
)

/*
parseFrontmatter splits on "---" to separate YAML metadata from markdown body.
Returns (frontmatter, markdown, ok). If there's no frontmatter, ok is false.
*/
func parseFrontmatter(content []byte) (frontmatter []byte, markdown []byte, ok bool) {
	parts := bytes.Split(content, []byte("---"))
	if len(parts) >= 3 {
		return parts[1], parts[2], true
	}
	return nil, content, false
}

/*
convertMarkdown turns markdown into HTML. Returns template.HTML so Go
doesn't escape it when rendering templates.
*/
func convertMarkdown(markdown []byte) (template.HTML, error) {
	var buf bytes.Buffer
	if err := mdParser.Convert(markdown, &buf); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

/*
collectMarkdownFiles walks a directory and returns all .md file paths.
*/
func collectMarkdownFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if filepath.Ext(path) == ".md" {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

/*
collectPosts grabs all markdown files from content/posts/ and parses them.
Bad files get logged but don't stop the build.
*/
func collectPosts() []Post {
	logger := NewLogger("posts")
	logger.Start()

	files, err := collectMarkdownFiles("./content/posts/")
	if err != nil {
		log.Printf("Warning: error walking posts directory: %v", err)
		return nil
	}

	posts := make([]Post, 0, len(files))
	for _, path := range files {
		post, err := parsePostData(path)
		if err != nil {
			log.Printf("Warning: failed to parse %s: %v", path, err)
			continue
		}
		logger.Item(post.Slug)
		posts = append(posts, post)
	}
	logger.Done()
	return posts
}

/*
parsePostData reads a single markdown file into a Post struct.
Pulls metadata from frontmatter, converts body to HTML, slug = filename.
*/
func parsePostData(filePath string) (Post, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return Post{}, err
	}

	var post Post
	frontmatter, markdown, ok := parseFrontmatter(content)
	if ok {
		if err := yaml.Unmarshal(frontmatter, &post); err != nil {
			return Post{}, err
		}
		html, err := convertMarkdown(markdown)
		if err != nil {
			return Post{}, err
		}
		post.Content = html
	}

	post.Slug = strings.TrimSuffix(filepath.Base(filePath), ".md")
	post.Filepath = filePath
	return post, nil
}

/*
collectProjects same as collectPosts but for the projects folder.
*/
func collectProjects() []Project {
	logger := NewLogger("projects")
	logger.Start()

	files, err := collectMarkdownFiles("./content/projects/")
	if err != nil {
		log.Printf("Warning: error walking projects directory: %v", err)
		return nil
	}

	projects := make([]Project, 0, len(files))
	for _, path := range files {
		project, err := parseProjectData(path)
		if err != nil {
			log.Printf("Warning: failed to parse %s: %v", path, err)
			continue
		}
		logger.Item(project.Slug)
		projects = append(projects, project)
	}
	logger.Done()
	return projects
}

/*
parseProjectData reads a markdown file and parses it into a Project struct.
Extracts YAML frontmatter for metadata (title, date, description, tags) and
converts the markdown body to HTML. The slug is derived from the filename.
*/
func parseProjectData(filePath string) (Project, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return Project{}, err
	}

	var project Project
	frontmatter, markdown, ok := parseFrontmatter(content)
	if ok {
		if err := yaml.Unmarshal(frontmatter, &project); err != nil {
			return Project{}, err
		}
		html, err := convertMarkdown(markdown)
		if err != nil {
			return Project{}, err
		}
		project.Content = html
	}

	project.Slug = strings.TrimSuffix(filepath.Base(filePath), ".md")
	project.Filepath = filePath
	return project, nil
}

/*
parsePageData reads a simple markdown file (no frontmatter) and
converts it to a Page struct with the given title. Used for static
pages like About and Changelog that don't need metadata.
*/
func parsePageData(filePath string, title string) (Page, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return Page{}, err
	}

	html, err := convertMarkdown(content)
	if err != nil {
		return Page{}, err
	}

	return Page{
		Title:   title,
		Content: html,
	}, nil
}

/*
loadSiteConfig reads the site configuration from config/site.yaml
and returns a SiteConfig struct with the parsed values.
*/
func loadSiteConfig(filePath string) (SiteConfig, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return SiteConfig{}, err
	}

	var config SiteConfig
	if err := yaml.Unmarshal(content, &config); err != nil {
		return SiteConfig{}, err
	}

	return config, nil
}
