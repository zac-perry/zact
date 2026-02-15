package main

import (
	"bufio"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

/*
clearPublicAndRebuild removes the entire public/ directory and recreates
the folder structure based on config/folder-config.txt. This ensures a
clean build by removing any stale files from previous builds.
*/
func clearPublicAndRebuild() {
	log.Println("Clearing public directory...")
	if err := os.RemoveAll("./public/"); err != nil {
		log.Fatalf("Error removing public directory: %v", err)
	}

	file, err := os.Open("./config/folder-config.txt")
	if err != nil {
		log.Fatalf("Error opening folder config: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		dir := scanner.Text()
		log.Printf("Creating directory: %s", dir)
		if err := os.Mkdir(dir, 0755); err != nil {
			log.Fatalf("Error creating directory %s: %v", dir, err)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading folder config: %v", err)
	}

	log.Println("Public directory structure rebuilt")
}

/*
copyStaticFiles recursively copies all files from static/ to public/.
This includes CSS, images, fonts, and any other static assets.
Directory structure is preserved during the copy.
*/
func copyStaticFiles() {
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

		return copyFile(path, destPath)
	})

	if err != nil {
		log.Fatalf("Error copying static files: %v", err)
	}
}

/*
copyFile copies a single file from src to dst.
Creates the destination file and copies all bytes from source.
*/
func copyFile(src, dst string) error {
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

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return err
	}

	log.Printf("Copied: %s -> %s", src, dst)
	return nil
}
