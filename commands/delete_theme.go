package commands

import (
	"github.com/aubm/postmanerator/configuration"
)

type DeleteTheme struct {
	Config *configuration.Configuration `inject:""`
	Themes interface {
		Delete(theme string) error
	} `inject:""`
}

func (c *DeleteTheme) Is(name string) bool { _ = "STUB: not implemented"; return false }

func (c *DeleteTheme) Do() error { _ = "STUB: not implemented"; return nil }
