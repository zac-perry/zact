package main

import "html/template"

/*
Post is a blog post. Title/Date/Tags come from YAML frontmatter,
Slug is just the filename without .md, Content is the rendered HTML.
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
Page is for simple pages like About or Changelog - no frontmatter, just content.
*/
type Page struct {
	Title   string
	Content template.HTML
}

/*
Project is like Post but with a Description field for the project summary.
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
SiteConfig holds stuff from config/site.yaml - intro text, social links, etc.
*/
type SiteConfig struct {
	Intro   string       `yaml:"intro"`
	Socials []SocialLink `yaml:"socials"`
}

/*
SocialLink is a name/url pair for footer links (github, twitter, etc).
*/
type SocialLink struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

/*
Pagination tracks which page we're on and whether there's prev/next pages.
Roman numeral versions are for that classical look.
*/
type Pagination struct {
	CurrentPage      int
	TotalPages       int
	CurrentPageRoman string
	TotalPagesRoman  string
	HasPrev          bool
	HasNext          bool
	PrevURL          string
	NextURL          string
}

/*
YearGroup bundles posts by year for the archive page.
*/
type YearGroup struct {
	Year  string
	Posts []Post
}
