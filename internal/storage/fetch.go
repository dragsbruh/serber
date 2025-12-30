package storage

import "math/rand/v2"

func (d *Storage) FetchCategory(category string, n uint64) []Post {
	items, ok := d.categories[category]
	if !ok {
		return nil
	}

	if n >= uint64(len(items)) {
		return items
	}

	shuffled := make([]Post, len(items))
	copy(shuffled, items)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled[:n]
}

func (d *Storage) FetchCategories() map[string]int {
	cache := d.categories
	categories := map[string]int{}

	for category, items := range cache {
		categories[category] = len(items)
	}

	return categories
}

func (d *Storage) FetchResourcePath(id string, index uint) (string, bool) {
	path, ok := d.resources[id]
	if !ok || len(path) <= int(index) {
		return "", false
	}

	return path[index], true
}
