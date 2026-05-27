package commands

import (
	"io"

	"github.com/aubm/postmanerator/configuration"
	"github.com/aubm/postmanerator/postman"
	"github.com/aubm/postmanerator/themes"
	"github.com/howeyc/fsnotify"
)

type Default struct {
	Config *configuration.Configuration `inject:""`
	Themes interface {
		Open(themeName string) (*themes.Theme, error)
		Download(themeName string) error
	} `inject:""`
	CollectionBuilder interface {
		FromFile(file string, options postman.BuilderOptions) (postman.Collection, error)
	} `inject:""`
	EnvironmentBuilder interface {
		FromFile(file string) (postman.Environment, error)
	} `inject:""`
	Renderer interface {
		Render(w io.Writer, theme *themes.Theme, collection postman.Collection) error
	} `inject:""`
}

func (c *Default) Is(name string) bool { _ = "STUB: not implemented"; return false }

func (c *Default) Do() error { _ = "STUB: not implemented"; return nil }

func (c *Default) validateUserInput() error { _ = "STUB: not implemented"; return nil }

func (c *Default) getPostmanEnvironment() (environment postman.Environment, err error) {
	_ = "STUB: not implemented"
	return *new(postman.Environment), nil
}

func (c *Default) getPostmanCollection(environment postman.Environment) (postman.Collection, error) {
	_ = "STUB: not implemented"
	return *new(postman.Collection), nil
}

func (c *Default) getTheme() (*themes.Theme, error) { _ = "STUB: not implemented"; return nil, nil }

func (c *Default) writeOutput(theme *themes.Theme, collection postman.Collection) {
	_ = "STUB: not implemented"
	return
}

func (c *Default) createOutputWriter() (io.WriteCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.WriteCloser), nil
}

func (c *Default) watchThemeFilesChanges(theme *themes.Theme, action func()) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Default) executeActionForEachWatcherEvent(watcher *fsnotify.Watcher, action func()) {
	_ = "STUB: not implemented"
	return
}

func (c *Default) sleep() { _ = "STUB: not implemented"; return }

type nopCloser struct {
	io.Writer
}

func (nopCloser) Close() error { _ = "STUB: not implemented"; return nil }
