package main

import (
	"strings"
	"testing"
)

func TestParseFrontmatterWithFrontmatter(t *testing.T) {
	content := []byte("---\ntitle: Hello\n---\n# Body\n")

	frontmatter, markdown, ok := parseFrontmatter(content)
	if !ok {
		t.Fatalf("expected ok = true")
	}
	if !strings.Contains(string(frontmatter), "title: Hello") {
		t.Errorf("frontmatter = %q, want it to contain %q", frontmatter, "title: Hello")
	}
	if !strings.Contains(string(markdown), "# Body") {
		t.Errorf("markdown = %q, want it to contain %q", markdown, "# Body")
	}
}

func TestParseFrontmatterWithoutFrontmatter(t *testing.T) {
	content := []byte("# Just a heading\n\nNo frontmatter here.")

	frontmatter, markdown, ok := parseFrontmatter(content)
	if ok {
		t.Fatalf("expected ok = false")
	}
	if frontmatter != nil {
		t.Errorf("frontmatter = %q, want nil", frontmatter)
	}
	if string(markdown) != string(content) {
		t.Errorf("markdown = %q, want %q", markdown, content)
	}
}

func TestConvertMarkdown(t *testing.T) {
	html, err := convertMarkdown([]byte("**bold** and _em_"))
	if err != nil {
		t.Fatalf("convertMarkdown returned error: %v", err)
	}
	if !strings.Contains(string(html), "<strong>bold</strong>") {
		t.Errorf("html = %q, want it to contain %q", html, "<strong>bold</strong>")
	}
}
