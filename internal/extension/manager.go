package extension

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func GetExtensions() map[string]Metadata {
	root := "./extensions"
	files := map[string]Metadata{}

	// Check if extensions directory exists
	if _, err := os.Stat(root); os.IsNotExist(err) {
		fmt.Printf("Extensions directory '%s' does not exist, creating it...\n", root)
		err := os.MkdirAll(root, 0755)
		if err != nil {
			fmt.Printf("Failed to create extensions directory: %v\n", err)
			return files
		}
		fmt.Printf("Extensions directory created successfully\n")
		return files
	}

	handler := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories (we only want files)
		if d.IsDir() {
			return nil
		}

		// Skip non-Lua files
		if !strings.HasSuffix(strings.ToLower(p), ".lua") {
			return nil
		}

		// Get absolute path to the file
		absPath := filepath.Join(root, p)
		absPath, err = filepath.Abs(absPath)
		if err != nil {
			fmt.Printf("Error getting absolute path for %s: %v\n", p, err)
			return nil
		}

		// Get metadata and add to map
		metadata := GetMetadata(absPath)
		files[absPath] = metadata
		
		// Use the correct field name - now it's Name (uppercase)
		fmt.Printf("Loaded extension: %s (%s)\n", absPath, metadata.Name)

		return nil
	}

	err := filepath.WalkDir(root, handler)
	if err != nil {
		fmt.Printf("Error walking extensions directory: %v\n", err)
	}

	fmt.Printf("Total extensions loaded: %d\n", len(files))
	return files
}

func shouldSkipDir(path string, d fs.DirEntry) bool {
	// Skip hidden directories (starting with .)
	if d.IsDir() && strings.HasPrefix(filepath.Base(path), ".") {
		return true
	}
	return false
}

func shouldSkipFile(path string, d fs.DirEntry) bool {
	// Skip hidden files and non-Lua files
	name := filepath.Base(path)
	if strings.HasPrefix(name, ".") {
		return true
	}
	if !strings.HasSuffix(strings.ToLower(name), ".lua") {
		return true
	}
	return false
}