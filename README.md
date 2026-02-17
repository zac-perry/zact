- [x] Convert markdown documents into html
- [x] render templates and inserts markdown content
- [ ] automate deployment with github actions

NOTE: Add format / template for the actual markdown posts maybe
- Needs the yaml header thing, etc. Provide an obsidian template for this
inspiration: 
- [https://codingwithsphere.com/](sphere)
- [https://codingchallenges.fyi/challenges/challenge-ssg](coding challenges)
- [https://isak.me/](isak.me)

## Structure
main.go -- most of the code 
public/ 
    - All sub dir for paths and html files to render 
    - posts/
    - projects/
    - tags/

templates/
    - all html templates

content/
    - markdown files in specified sub directories
    - posts/ etc

static/
    - images
    - css

# TODO next: 
- [x] Function to parse the md to html for individual posts. Then, integrate with the posts template.
- [x] Work on the functions to parse out the html and stuff for other pages

# TODO at some point
- [x] work on a theme for the site, start CSS :(
- [ ] github actions stuff
- [x] add a latest posts page
- [x] Add a project page
- [x] Add an about page
- [x] add a change log page
- [ ] buy a domain name i guess
- [ ] Actually populate the about page, projects page, changelog, etc.

---

## Workflow: Publishing a New Post

Assuming the site is set up to deploy via GitHub Actions (pushing to `main` triggers a build and deploy to GitHub Pages):

### 1. Create the post

Create a new `.md` file in `content/posts/`:

```markdown
---
title: Your Post Title
date: 2024-03-15
tags:
  - tag1
  - tag2
---

Your content here. Supports **bold**, *italic*, `code`, and all standard markdown.
```

The filename becomes the URL slug (e.g., `my-new-post.md` → `/posts/my-new-post/`).

### 2. Preview locally

```bash
make && ./bin/main
```

Then visit `http://localhost:8080` to check how it looks.

### 3. Commit and push

```bash
git add content/posts/your-post.md
git commit -m "Add post: Your Post Title"
git push origin main
```

GitHub Actions will automatically build and deploy the site.

### Adding a Project

Same process, but create the file in `content/projects/` with a `description` field:

```markdown
---
title: Project Name
date: 2024-03-15
description: A brief one-liner about the project
tags:
  - go
  - web
---

Full project description and details here.
```

