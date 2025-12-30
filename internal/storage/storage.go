package storage

import (
	"github.com/dragsbruh/serber/internal/config"
)

type Size struct {
	Width  uint `json:"width"`
	Height uint `json:"height"`
}

type Image struct {
	Src        string `json:"src"`                  // link to raw (preferably full res) image file
	Thumbnail  string `json:"thumbnail"`            // link to thumbnail of image file
	Size       *uint  `json:"size,omitempty"`       // (optional) file size in bytes
	Resolution *Size  `json:"resolution,omitempty"` // (optional) size of image
}

type Post struct {
	ID         string  `json:"id"`                   // every image must have a unique id. this can be a uuid but does not have to be
	Source     *string `json:"source,omitempty"`     // (optional) source is the link to where the image was acquired from (say x.com post) or any author attribution really
	AuthorName *string `json:"authorName,omitempty"` // (optional) name of author, eg: artist (if artwork)
	Images     []Image `json:"images"`
}

type Storage struct {
	cfg        *config.Cfg
	categories map[string][]Post
	resources  map[string][]string // Post.ID to paths of images
}

func NewStorage(cfg *config.Cfg) *Storage {
	return &Storage{
		cfg:        cfg,
		categories: map[string][]Post{},
	}
}
