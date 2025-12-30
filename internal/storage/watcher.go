package storage

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/rs/zerolog/log"
)

func (d *Storage) WatchDaemon(ctx context.Context) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("watcher: %w", err)
	}

	updateTree, err := watchTree(watcher, d.cfg.FilePaths.JsonDir)
	if err != nil {
		return fmt.Errorf("watch jsondir: %w", err)
	}

	var timer *time.Timer

	for {
		select {
		case <-ctx.Done():
			return nil
		case ev := <-watcher.Events:
			if ev.Has(fsnotify.Create) || ev.Has(fsnotify.Rename) {
				updateTree(ev)
			}

			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(time.Millisecond*500, func() {
				if err := d.Update(); err != nil {
					log.Err(err).Msg("error updating json cache")
				}
			})
		case err := <-watcher.Errors:
			log.Err(err).Msg("error in fsnotify watcher")
		}
	}
}

func watchTree(watcher *fsnotify.Watcher, root string) (func(ev fsnotify.Event) error, error) {
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if err := watcher.Add(path); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walkdir: %w", err)
	}

	return func(ev fsnotify.Event) error {
		stat, err := os.Stat(ev.Name)
		if err != nil || !stat.IsDir() {
			return nil
		}

		return watcher.Add(ev.Name)
	}, nil
}
