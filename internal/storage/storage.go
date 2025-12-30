package storage

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand"
	"path/filepath"

	"github.com/dragsbruh/serber/internal/config"
)

type Storage struct {
	cfg   *config.Cfg
	items map[string][]json.RawMessage
}

func NewStorage(cfg *config.Cfg) *Storage {
	return &Storage{
		cfg:   cfg,
		items: map[string][]json.RawMessage{},
	}
}

func (d *Storage) Update() error {
	entries, err := fs.ReadDir(d.cfg.JsonFS, ".")
	if err != nil {
		return fmt.Errorf("read categories: %w", err)
	}

	cache := map[string][]json.RawMessage{}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()

		entries, err := d.fetchLiveCategory(name)
		if err != nil {
			return fmt.Errorf("fetch category %s: %w", name, err)
		}

		cache[name] = entries
	}

	d.items = cache // should be atomic

	return nil
}

func (d *Storage) Categories() map[string]int {
	cache := d.items
	categories := map[string]int{}

	for category, items := range cache {
		categories[category] = len(items)
	}

	return categories
}

func (d *Storage) fetchLiveCategory(category string) ([]json.RawMessage, error) {
	fileEntries, err := fs.ReadDir(d.cfg.JsonFS, category)
	if err != nil {
		return nil, fmt.Errorf("read category: %w", err)
	}

	objects := []json.RawMessage{}

	for _, entry := range fileEntries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		file, err := d.cfg.JsonFS.Open(filepath.Join(category, name))
		if err != nil {
			return nil, fmt.Errorf("open file %s: %w", name, err)
		}

		var msg json.RawMessage
		if err := json.NewDecoder(file).Decode(&msg); err != nil {
			file.Close()
			return nil, fmt.Errorf("json decode: %w", err)
		}

		objects = append(objects, msg)
	}

	return objects, nil
}

func (d *Storage) FetchCategory(category string, n uint64) []json.RawMessage {
	items, ok := d.items[category]
	if !ok {
		return nil
	}

	if n >= uint64(len(items)) {
		return items
	}

	shuffled := make([]json.RawMessage, len(items))
	copy(shuffled, items)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled[:n]
}
