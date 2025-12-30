package storage

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
)

func (d *Storage) ScanCategory(category string) ([]Post, error) {
	fileEntries, err := fs.ReadDir(d.cfg.JsonFS, category)
	if err != nil {
		return nil, fmt.Errorf("read category: %w", err)
	}

	posts := []Post{}

	for _, entry := range fileEntries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		file, err := d.cfg.JsonFS.Open(filepath.Join(category, name))
		if err != nil {
			return nil, fmt.Errorf("open file %s: %w", name, err)
		}

		var post Post
		if err := json.NewDecoder(file).Decode(&post); err != nil {
			file.Close()
			return nil, fmt.Errorf("json decode: %w", err)
		}
		file.Close()

		posts = append(posts, post)
	}

	return posts, nil
}

func (d *Storage) ScanResources(category string) (map[string][]string, error) {
	postEntries, err := fs.ReadDir(d.cfg.ImagesFS, category)
	if err != nil {
		return nil, fmt.Errorf("read category: %w", err)
	}

	files := map[string][]string{}

	for _, entry := range postEntries {
		if !entry.IsDir() {
			continue
		}

		postID := entry.Name()

		fileEntries, err := fs.ReadDir(d.cfg.ImagesFS, filepath.Join(category, postID))
		if err != nil {
			return nil, fmt.Errorf("read entries for %s/%s: %w", category, postID, err)
		}

		if len(fileEntries) == 0 {
			continue
		}

		for _, entry := range fileEntries {
			files[postID] = append(files[postID], filepath.Join(category, postID, entry.Name()))
		}
	}

	return files, nil
}

func (d *Storage) ScanAllCategories() (map[string][]Post, error) {
	categories := map[string][]Post{}

	entries, err := fs.ReadDir(d.cfg.JsonFS, ".")
	if err != nil {
		return nil, fmt.Errorf("read categories: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()
		items, err := d.ScanCategory(name)
		if err != nil {
			return nil, fmt.Errorf("scan category %s: %w", name, err)
		}

		if len(items) == 0 {
			continue
		}

		categories[name] = items
	}

	return categories, nil
}

func (d *Storage) ScanAllResources() (map[string][]string, error) {
	resources := map[string][]string{}

	entries, err := fs.ReadDir(d.cfg.ImagesFS, ".")
	if err != nil {
		return nil, fmt.Errorf("read resource categories: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()

		items, err := d.ScanResources(name)
		if err != nil {
			return nil, fmt.Errorf("scan resource for %s: %w", name, err)
		}
		maps.Copy(resources, items)
	}

	return resources, nil
}

func (d *Storage) Update() error {
	categories, err := d.ScanAllCategories()
	if err != nil {
		return fmt.Errorf("scan all categories: %w", err)
	}

	if d.cfg.ImagesFS != nil {
		resources, err := d.ScanAllResources()
		if err != nil {
			return fmt.Errorf("scan all resources: %w", err)
		}
		d.resources = resources
	}

	d.categories = categories

	return nil
}
