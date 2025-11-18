package extension

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

func GetExtensions() map[string]Metadata {
	root := "./extensions"
	files := map[string]Metadata{}

	handler := func(p string, d fs.DirEntry, err error) error {

		switch {
		case err != nil:
			return err
		case shouldSkipDir(p, d):
			return fs.SkipDir
		case d.IsDir():
			return nil
		case shouldSkipFile(p, d):
			return nil
		default:
			fqn, e := filepath.Abs(path.Join(root, p))
			if e != nil {
				return e
			}
			metadata := GetMetadata(fqn)
			files[fqn] = metadata
		}

		return nil
	}

	err := fs.WalkDir(os.DirFS(root), ".", handler)
	if err != nil {
		panic(err)
	}

	for fqn, contents := range files {
		fmt.Printf("%s: %s\n", fqn, contents.name)
	}

	return files
}

func shouldSkipDir(path string, d fs.DirEntry) (skip bool) {
	// TODO: set skip to true to indicate that this directory should be skipped.
	// If the current direcotry entry is a file and this returns true, then
	// the remainder of its containing directory are skipped.
	return skip
}

func shouldSkipFile(path string, d fs.DirEntry) (skip bool) {
	// TODO: set skip to true to ignore this file
	return skip
}
