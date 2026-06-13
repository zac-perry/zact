# Zact

Zact is a minimal static site generator written in Go. It converts Markdown content into a themed, statically-hosted website — no client-side framework, no build complexity, just Go templates and Markdown.

This repo is both the generator itself and the source for the site it builds.

## Features

- Markdown → HTML via [Goldmark](https://github.com/yuin/goldmark) (syntax highlighting, footnotes, etc.)
- YAML frontmatter for post/project metadata
- Go `html/template` based layouts
- Automatic tag pages, archive, and pagination
- Static asset handling with image optimization

## Structure

```
main.go         -- entry point, build orchestration
builders.go     -- page builder functions (home, posts, projects, tags, etc.)
content.go      -- markdown parsing and content collection
types.go        -- shared data structs
utils.go        -- helpers (logging, file copying, image optimization, etc.)

content/        -- markdown source files
  posts/
  projects/
  about.md
  changelog.md

templates/      -- Go HTML templates for each page type

static/         -- images, CSS, JS (copied as-is to public/)

public/         -- generated site output (build artifact)
```

## Building

```bash
make && ./bin/main
```

This builds the site into `public/` and serves it locally at `http://localhost:8080`.

## Publishing Content

See [WORKFLOW.md](WORKFLOW.md) for the steps to write and publish a new post or project.
