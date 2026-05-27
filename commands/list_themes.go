package commands

import (
	"github.com/aubm/postmanerator/configuration"
)

type ListThemes struct {
	Config *configuration.Configuration `inject:""`
	Themes interface {
		List() ([]string, error)
	} `inject:""`
}

func (c *ListThemes) Is(name string) bool { _ = "STUB: not implemented"; return false }

func (c *ListThemes) Do() error { _ = "STUB: not implemented"; return nil }
