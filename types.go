package main

import "html/template"

/*
Post represents a blog post parsed from a markdown file.
The Title, Date, and Tags fields are populated from YAML frontmatter.
Slug is derived from the filename, and Content holds the rendered HTML.
*/
type Post struct {
	Title    string   `yaml:"title"`
	Date     string   `yaml:"date"`
	Tags     []string `yaml:"tags"`
	Slug     string
	Filepath string
	Content  template.HTML
}

/*
Page represents a simple static page (like About or Changelog).
Unlike Post, it has no frontmatter - just a title and rendered HTML content.
*/
type Page struct {
	Title   string
	Content template.HTML
}

/*
Project represents a portfolio project parsed from a markdown file.
Similar to Post, but includes a Description field for project summaries.
The frontmatter fields are: title, date, description, and tags.
*/
type Project struct {
	Title       string   `yaml:"title"`
	Date        string   `yaml:"date"`
	Description string   `yaml:"description"`
	Tags        []string `yaml:"tags"`
	Slug        string
	Filepath    string
	Content     template.HTML
}

/*
SiteConfig holds global configuration values for the site.
Loaded from config/site.yaml. Contains the intro text and
other site-wide settings.
*/
type SiteConfig struct {
	Intro string `yaml:"intro"`
}
