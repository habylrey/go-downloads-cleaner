package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Config struct {
	Dir     string
	DryRun  bool
	Verbose bool
}

type Stats struct {
	TotalFiles         int
	FilesToProcess     int
	IgnoredFiles       int
	SkippedDirs        int
	MovedFiles         int
	RenamedScreenshots int
	Errors             int
	Extensions         map[string]int
	Categories         map[string]int
}

var extensionCategories = map[string]string{
	".pdf":  "Documents",
	".doc":  "Documents",
	".docx": "Documents",
	".txt":  "Documents",
	".md":   "Documents",
	".rtf":  "Documents",
	".xls":  "Documents",
	".xlsx": "Documents",
	".ppt":  "Documents",
	".pptx": "Documents",

	".png":  "Images",
	".jpg":  "Images",
	".jpeg": "Images",
	".gif":  "Images",
	".webp": "Images",
	".svg":  "Images",
	".heic": "Images",

	".zip": "Archives",
	".rar": "Archives",
	".7z":  "Archives",
	".tar": "Archives",
	".gz":  "Archives",

	".mp4":  "Videos",
	".mov":  "Videos",
	".avi":  "Videos",
	".mkv":  "Videos",
	".webm": "Videos",

	".mp3":  "Audio",
	".wav":  "Audio",
	".flac": "Audio",
	".m4a":  "Audio",
	".ogg":  "Audio",

	".go":   "Code",
	".js":   "Code",
	".ts":   "Code",
	".py":   "Code",
	".java": "Code",
	".json": "Code",
	".yaml": "Code",
	".yml":  "Code",
	".sql":  "Code",

	".dmg": "Installers",
	".pkg": "Installers",
	".exe": "Installers",
	".msi": "Installers",
	".deb": "Installers",
	".rpm": "Installers",
}

func expandHome(path string) (string, error) {
	if path == "" {
		return "", errors.New("path is empty")
	}

	if path == "~" {
		return os.UserHomeDir()
	}

	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		return filepath.Join(home, path[2:]), nil
	}

	return path, nil
}

func categoryForExt(ext string) string {
	ext = strings.ToLower(ext)
	if category, ok := extensionCategories[ext]; ok {
		return category
	}

	return "Other"
}

func isIgnoredFile(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}

	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".crdownload" || ext == ".part" || ext == ".tmp"
}

func isScreenshot(name string) bool {
	lowerName := strings.ToLower(name)
	markers := []string{
		"screenshot",
		"screen shot",
		"снимок экрана",
		"скриншот",
	}

	for _, marker := range markers {
		if strings.Contains(lowerName, marker) {
			return true
		}
	}

	return false
}

func uniquePath(path string) string {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return path
	}

	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(filepath.Base(path), ext)

	for i := 1; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
	}
}

func processFile(path string, config Config) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return nil
	}

	name := info.Name()
	if isIgnoredFile(name) {
		if config.Verbose {
			fmt.Printf("Skipped: %s (ignored hidden or temporary file)\n", path)
		}
		return nil
	}

	ext := strings.ToLower(filepath.Ext(name))
	category := categoryForExt(ext)
	destinationDir := filepath.Join(config.Dir, category)
	destinationName := name

	if isScreenshot(name) {
		destinationName = info.ModTime().Format("2006-01-02_15-04") + ext
	}

	destinationPath := uniquePath(filepath.Join(destinationDir, destinationName))

	if config.Verbose {
		fmt.Printf("Category: %s -> %s (extension: %s)\n", path, category, formatLabel(ext))
		if isScreenshot(name) {
			fmt.Printf("Rename: %s -> %s (screenshot, modification time: %s)\n", name, filepath.Base(destinationPath), info.ModTime().Format(time.RFC3339))
		}
	}

	if config.DryRun {
		fmt.Printf("Would move: %s -> %s\n", path, destinationPath)
		return nil
	}

	if err := os.MkdirAll(destinationDir, 0755); err != nil {
		return err
	}

	if _, err := os.Stat(destinationPath); err == nil {
		return fmt.Errorf("destination already exists: %s", destinationPath)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if err := os.Rename(path, destinationPath); err != nil {
		return err
	}

	fmt.Printf("Moved: %s -> %s\n", path, destinationPath)
	return nil
}

func newStats() Stats {
	return Stats{
		Extensions: make(map[string]int),
		Categories: make(map[string]int),
	}
}

func formatLabel(ext string) string {
	ext = strings.ToLower(ext)
	if ext == "" {
		return "no extension"
	}

	return ext
}

func printSummary(stats Stats, dryRun bool) {
	action := "Moved"
	categoryTitle := "Moved by category"
	if dryRun {
		action = "Would move"
		categoryTitle = "Would move by category"
	}

	fmt.Println()
	fmt.Println("Summary:")
	fmt.Printf("Files in root: %d\n", stats.TotalFiles)
	fmt.Printf("Files to process: %d\n", stats.FilesToProcess)
	fmt.Printf("Ignored files: %d\n", stats.IgnoredFiles)
	fmt.Printf("Skipped directories: %d\n", stats.SkippedDirs)
	fmt.Printf("%s files: %d\n", action, stats.MovedFiles)
	fmt.Printf("Renamed screenshots: %d\n", stats.RenamedScreenshots)
	fmt.Printf("Errors: %d\n", stats.Errors)

	printCountMap("Found formats", stats.Extensions)
	printCountMap(categoryTitle, stats.Categories)
}

func printCountMap(title string, counts map[string]int) {
	fmt.Printf("%s:\n", title)
	if len(counts) == 0 {
		fmt.Println("  none: 0")
		return
	}

	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		fmt.Printf("  %s: %d\n", key, counts[key])
	}
}

func main() {
	config := Config{}

	flag.StringVar(&config.Dir, "dir", "~/Downloads", "directory to organize")
	flag.BoolVar(&config.DryRun, "dry-run", false, "print planned moves without changing files")
	flag.BoolVar(&config.Verbose, "verbose", false, "print detailed information")
	flag.Parse()

	dir, err := expandHome(config.Dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error expanding directory: %v\n", err)
		os.Exit(1)
	}
	config.Dir = filepath.Clean(dir)

	entries, err := os.ReadDir(config.Dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading directory %s: %v\n", config.Dir, err)
		os.Exit(1)
	}

	stats := newStats()

	for _, entry := range entries {
		path := filepath.Join(config.Dir, entry.Name())

		if entry.IsDir() {
			stats.SkippedDirs++
			if config.Verbose {
				fmt.Printf("Skipped: %s (directory)\n", path)
			}
			continue
		}

		stats.TotalFiles++

		name := entry.Name()
		if isIgnoredFile(name) {
			stats.IgnoredFiles++
			if config.Verbose {
				fmt.Printf("Skipped: %s (ignored hidden or temporary file)\n", path)
			}
			continue
		}

		ext := strings.ToLower(filepath.Ext(name))
		category := categoryForExt(ext)
		screenshot := isScreenshot(name)

		stats.FilesToProcess++
		stats.Extensions[formatLabel(ext)]++

		if err := processFile(path, config); err != nil {
			stats.Errors++
			fmt.Fprintf(os.Stderr, "Error processing %s: %v\n", path, err)
			continue
		}

		stats.MovedFiles++
		stats.Categories[category]++
		if screenshot {
			stats.RenamedScreenshots++
		}
	}

	printSummary(stats, config.DryRun)
}
