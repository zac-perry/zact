package main

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

// MaxImageWidth is the maximum width for optimized images
const MaxImageWidth = 1200

// Logger provides structured logging for the build process
type Logger struct {
	section string
	count   int
}

// NewLogger creates a logger for a build section
func NewLogger(section string) *Logger {
	return &Logger{section: section}
}

// Start prints the section header
func (l *Logger) Start() {
	fmt.Printf("\n[%s]\n", l.section)
}

// Item logs a single item being processed
func (l *Logger) Item(name string) {
	l.count++
	fmt.Printf("  → %s\n", name)
}

// Done prints the completion summary
func (l *Logger) Done() {
	fmt.Printf("  ✓ %d %s\n", l.count, l.section)
}

// Info prints an informational message
func LogInfo(msg string) {
	fmt.Printf("  %s\n", msg)
}

// LogSection prints a section divider
func LogSection(name string) {
	fmt.Printf("\n━━━ %s ━━━\n", name)
}

/*
clearPublicAndRebuild removes the entire public/ directory and recreates
the folder structure based on config/folder-config.txt. This ensures a
clean build by removing any stale files from previous builds.
*/
func clearPublicAndRebuild() {
	LogSection("Building Site")
	fmt.Println("Clearing public directory...")

	if err := os.RemoveAll("./public/"); err != nil {
		log.Fatalf("Error removing public directory: %v", err)
	}

	file, err := os.Open("./config/folder-config.txt")
	if err != nil {
		log.Fatalf("Error opening folder config: %v", err)
	}
	defer file.Close()

	var dirCount int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		dir := scanner.Text()
		if err := os.Mkdir(dir, 0755); err != nil {
			log.Fatalf("Error creating directory %s: %v", dir, err)
		}
		dirCount++
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading folder config: %v", err)
	}

	fmt.Printf("Created %d directories\n", dirCount)
}

/*
copyStaticFiles recursively copies all files from static/ to public/.
This includes CSS, images, fonts, and any other static assets.
Directory structure is preserved during the copy.
*/
func copyStaticFiles() {
	logger := NewLogger("static")
	logger.Start()

	err := filepath.Walk("./static/", func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if path == "./static/" {
			return nil
		}

		relPath, err := filepath.Rel("./static/", path)
		if err != nil {
			return err
		}

		destPath := filepath.Join("./public/", relPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, 0755)
		}

		logger.Item(relPath)

		// Optimize images, copy other files
		if isImageFile(path) {
			if err := optimizeImage(path, destPath); err != nil {
				return copyFile(path, destPath)
			}
			return nil
		}

		return copyFileQuiet(path, destPath)
	})

	if err != nil {
		log.Fatalf("Error copying static files: %v", err)
	}
	logger.Done()
}

/*
copyFile copies a single file from src to dst.
Creates the destination file and copies all bytes from source.
*/
func copyFile(src, dst string) error {
	if err := copyFileQuiet(src, dst); err != nil {
		return err
	}
	log.Printf("Copied: %s -> %s", src, dst)
	return nil
}

/*
copyFileQuiet copies a file without logging.
*/
func copyFileQuiet(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

/*
isImageFile checks if a file is an image based on extension.
Supports common web image formats: jpg, jpeg, png, gif, webp.
*/
func isImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return true
	}
	return false
}

/*
optimizeImage resizes an image if it exceeds MaxImageWidth.
Maintains aspect ratio and saves with reasonable quality.
Returns error if processing fails.
*/
func optimizeImage(src, dst string) error {
	img, err := imaging.Open(src)
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	width := bounds.Dx()

	// Only resize if image is wider than max
	if width > MaxImageWidth {
		img = imaging.Resize(img, MaxImageWidth, 0, imaging.Lanczos)
		log.Printf("Optimized: %s (%dpx -> %dpx)", src, width, MaxImageWidth)
	}

	// Determine format from extension
	ext := strings.ToLower(filepath.Ext(dst))
	switch ext {
	case ".jpg", ".jpeg":
		return imaging.Save(img, dst, imaging.JPEGQuality(85))
	case ".png":
		return imaging.Save(img, dst, imaging.PNGCompressionLevel(6))
	default:
		return imaging.Save(img, dst)
	}
}

/*
toRoman converts an integer to a Roman numeral string.
Supports numbers 1-3999. Used for classical pagination styling.
*/
func toRoman(num int) string {
	if num <= 0 || num > 3999 {
		return fmt.Sprintf("%d", num)
	}

	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}

	var result strings.Builder
	for i, v := range values {
		for num >= v {
			result.WriteString(symbols[i])
			num -= v
		}
	}
	return result.String()
}
