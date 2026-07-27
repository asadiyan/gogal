package main

import (
	"os"
	"path/filepath"
	"strings"
)

func scanDirectory(path string, images []Image) ([]Image, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			childPath := filepath.Join(path, entry.Name())

			images, err = scanDirectory(childPath, images)
			if err != nil {
				return nil, err
			}

			continue
		}

		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		fullPath := filepath.Join(path, name)

		switch ext {
		case ".jpj", ".jpeg", ".png", ".gif":
			img := Image{Path: fullPath}
			images = append(images, img)
		}

	}

	return images, nil
}

func scanImages(path string) ([]Image, error) {
	var images []Image

	images, err := scanDirectory(path, images)
	if err != nil {
		return nil, err
	}

	return images, nil
}
