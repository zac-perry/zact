# Workflow: Publishing Content

The site is setup to deploy via GitHub Actions. When a new change is pushed to main, it will trigger a build and deploy to GitHub pages.

## Publishing a New Post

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

## Adding a Project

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
