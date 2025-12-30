package config

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type FilePaths struct {
	JsonDir   string
	ImagesDir string
}

type Cfg struct {
	Addr           string
	JsonFS         fs.FS
	ImagesFS       fs.FS
	ReloadInterval time.Duration
	MaxCount       uint64
	DefaultCount   uint64

	FilePaths FilePaths
}

func Load() (*Cfg, error) {
	var err error
	godotenv.Load()

	addr, ok := os.LookupEnv("ADDR")
	if !ok {
		return nil, fmt.Errorf("ADDR not set")
	}

	jsonDir, ok := os.LookupEnv("JSON_DIR")
	if !ok {
		return nil, fmt.Errorf("JSON_DIR not set")
	}

	var imagesDir fs.FS = nil
	imagesDirStr, ok := os.LookupEnv("IMAGES_DIR")
	if ok {
		imagesDir = os.DirFS(imagesDirStr)
	}

	reloadInterval := time.Minute * 30
	reloadIntervalStr, ok := os.LookupEnv("RELOAD_INTERVAL")
	if ok {
		reloadInterval, err = time.ParseDuration(reloadIntervalStr)
		if err != nil {
			return nil, fmt.Errorf("invalid reload interval: %w", err)
		}
	}

	maxCount := uint64(30)
	maxCountStr, ok := os.LookupEnv("MAX_COUNT")
	if ok {
		maxCount, err = strconv.ParseUint(maxCountStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid max count: %w", err)
		}
	}

	defaultCount := uint64(15)
	defaultCountStr, ok := os.LookupEnv("DEFAULT_COUNT")
	if ok {
		defaultCount, err = strconv.ParseUint(defaultCountStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid default count: %w", err)
		}
	}

	jsonDir, err = filepath.Abs(jsonDir)
	if err != nil {
		return nil, fmt.Errorf("get jsondir abspath: %w", err)
	}
	if imagesDir != nil {
		imagesDirStr, err = filepath.Abs(imagesDirStr)
		if err != nil {
			return nil, fmt.Errorf("get imagesdir abspath: %w", err)
		}
	}

	return &Cfg{
		Addr:           addr,
		JsonFS:         os.DirFS(jsonDir),
		ImagesFS:       imagesDir,
		ReloadInterval: reloadInterval,
		MaxCount:       maxCount,
		DefaultCount:   defaultCount,
		FilePaths: FilePaths{
			JsonDir:   jsonDir,
			ImagesDir: imagesDirStr,
		},
	}, nil
}
