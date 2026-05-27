package commands

import (
	"github.com/aubm/postmanerator/configuration"
)

type GetTheme struct {
	Config *configuration.Configuration `inject:""`
	Themes interface {
		Download(themeName string) error
	} `inject:""`
}

func (c *GetTheme) Is(name string) bool { _ = "STUB: not implemented"; return false }

func (c *GetTheme) Do() error { _ = "STUB: not implemented"; return nil }
